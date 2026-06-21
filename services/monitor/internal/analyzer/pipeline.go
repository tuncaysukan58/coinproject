// Package analyzer, ham tick selinden "analize deger" adaylari suzer ve
// bunlari sinirli sayida es zamanli isciyle (worker pool) Ollama'ya gonderir.
//
// Neden gate + worker pool?
//   - !miniTicker@arr saniyede binlerce tick uretir; hepsini LLM'e gondermek
//     hem anlamsiz hem de Ollama'yi bogar.
//   - Anomali esigi (ani % degisim + yeterli hacim) yalnizca ilginc coinleri secer.
//   - Sembol bazli cooldown ayni coini saniyede defalarca analiz etmeyi engeller.
//   - Semaphore (bounded concurrency) Ollama'ya es zamanli yuku sinirlar.
package analyzer

import (
	"context"
	"log/slog"
	"math"
	"sync"
	"time"

	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/dexscreener"
	"cryptoradar/monitor/internal/filter"
	"cryptoradar/monitor/internal/notifier"
	"cryptoradar/monitor/internal/ollama"
	"cryptoradar/monitor/internal/storage"
)

// Pipeline, tick akisini analize donusturen orkestratordur.
type Pipeline struct {
	cfg         config.AnalysisConfig
	stopLossPct float64
	filter      *filter.Gate
	client   *ollama.Client
	store    *storage.Store      // nil ise persistence kapali (yalnizca loglanir)
	notifier *notifier.Client    // nil ise Telegram bildirimi kapali
	dex      *dexscreener.Client // nil ise on-chain zenginlestirme kapali
	logger   *slog.Logger

	sem chan struct{} // es zamanli analiz tavani (bounded concurrency)

	mu       sync.Mutex
	lastSeen map[string]time.Time // sembol -> son analiz zamani (cooldown)
	wg       sync.WaitGroup
}

// New, yeni bir analiz pipeline'i olusturur. store, notify ve dex nil olabilir;
// nil olanlar icin ilgili adim (persistence / bildirim / on-chain) atlanir.
func New(cfg config.AnalysisConfig, filterCfg config.FilterConfig, gate *filter.Gate, client *ollama.Client, store *storage.Store, notify *notifier.Client, dex *dexscreener.Client, logger *slog.Logger) *Pipeline {
	return &Pipeline{
		cfg:         cfg,
		stopLossPct: filterCfg.StopLossPct,
		filter:      gate,
		client:   client,
		store:    store,
		notifier: notify,
		dex:      dex,
		logger:   logger,
		sem:      make(chan struct{}, cfg.MaxConcurrent),
		lastSeen: make(map[string]time.Time),
	}
}

// Run, in kanalindan gelen tick'leri tuketir, anomali adaylarini suzer ve
// asenkron olarak analize gonderir. ctx iptal edilince devam eden tum
// analizlerin bitmesini bekleyip doner (graceful drain).
func (p *Pipeline) Run(ctx context.Context, in <-chan binance.CoinData) {
	defer p.wg.Wait()

	for {
		select {
		case <-ctx.Done():
			return
		case coin, ok := <-in:
			if !ok {
				return
			}
			if !p.shouldAnalyze(coin) {
				continue
			}
			p.dispatch(ctx, coin)
		}
	}
}

// shouldAnalyze, bir tick'in anomali esigini gecip gecmedigini ve cooldown
// suresinin dolup dolmadigini kontrol eder. ONEMLI: burada lastSeen MUTASYONA
// UGRATILMAZ; cooldown yalnizca analiz gercekten basladiginda (dispatch'te
// semaphore alindiginda) set edilir. Boylece worker'lar doluyken atlanan bir
// coin yanlislikla "analiz edildi" sayilip cooldown'a girmez.
func (p *Pipeline) shouldAnalyze(coin binance.CoinData) bool {
	if !p.cfg.Enabled {
		return false
	}

	if p.filter != nil && !p.filter.AllowAnalyze(coin.Symbol) {
		return false
	}

	// Anomali kapisi: yeterli oynaklik VE yeterli likidite.
	if math.Abs(coin.ChangePct) < p.cfg.MinChangePct || coin.QuoteVol < p.cfg.MinQuoteVol {
		return false
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if last, ok := p.lastSeen[coin.Symbol]; ok && time.Since(last) < p.cfg.Cooldown {
		return false
	}
	return true
}

// dispatch, bir analizi worker pool uzerinden asenkron baslatir.
//
// Semaphore'u BLOKLAMADAN (non-blocking) almaya calisir: tum worker'lar
// mesgulse bu tick atlanir ve cooldown set EDILMEZ. Ayni coin bir sonraki
// tick'te (Binance saniyede bir gonderir) tekrar denenir. Bu sayede ana
// tuketim dongusu hicbir zaman bloklanmaz; WS mesajlari birikip dusmez.
func (p *Pipeline) dispatch(ctx context.Context, coin binance.CoinData) {
	select {
	case p.sem <- struct{}{}:
		// worker slotu alindi, devam.
	default:
		// Tum worker'lar mesgul: bu tick'i atla (cooldown'a yazma).
		p.logger.Debug("analiz kuyrugu dolu, tick atlandi", "symbol", coin.Symbol)
		return
	}

	// Analiz gercekten basliyor: cooldown'u simdi set et.
	p.mu.Lock()
	p.lastSeen[coin.Symbol] = time.Now()
	p.mu.Unlock()

	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer func() { <-p.sem }()

		p.logger.Info("anomali tespit edildi, analiz ediliyor",
			"symbol", coin.Symbol,
			"change_pct", round2(coin.ChangePct),
			"quote_vol", coin.QuoteVol,
		)

		// On-chain zenginlestirme (best-effort): hata/eslesme yoksa nil ile devam.
		onchain := p.fetchOnChain(ctx, coin.Symbol)

		result, err := p.client.AnalyzeCoin(ctx, coin, onchain)
		if err != nil {
			p.logger.Warn("analiz basarisiz", "symbol", coin.Symbol, "hata", err)
			return
		}

		p.logger.Info("analiz tamamlandi",
			"symbol", result.Symbol,
			"score", result.Score,
			"risk", result.Risk,
			"summary", result.Summary,
		)

		p.persist(ctx, coin, result, onchain)
		p.notify(ctx, coin, result, onchain)
	}()
}

// fetchOnChain, dex client varsa sembolun base asset'i icin on-chain veri
// ceker. Hata veya eslesme yoksa nil doner (best-effort; analizi engellemez).
func (p *Pipeline) fetchOnChain(ctx context.Context, symbol string) *dexscreener.OnChainData {
	if p.dex == nil {
		return nil
	}
	base := binance.BaseAsset(symbol)
	oc, err := p.dex.Lookup(ctx, base)
	if err != nil {
		p.logger.Debug("on-chain veri alinamadi", "symbol", symbol, "hata", err)
		return nil
	}
	return oc
}

// persist, analiz sonucunu (varsa) veritabanina yazar. store nil ise sessizce
// atlanir. Yazma hatasi analiz akisini durdurmaz; yalnizca loglanir.
func (p *Pipeline) persist(ctx context.Context, coin binance.CoinData, result ollama.Analysis, onchain *dexscreener.OnChainData) {
	if p.store == nil {
		return
	}

	rec := &storage.AnalysisRecord{
		Symbol:    coin.Symbol,
		Price:     coin.Price,
		ChangePct: coin.ChangePct,
		QuoteVol:  coin.QuoteVol,
		EventAt:   coin.EventAt,
		Score:     result.Score,
		Risk:      result.Risk,
		Summary:   result.Summary,
		Model:     result.Model,
		Outcome:   storage.OutcomePending,
	}

	plan := binance.BuildTradePlan(coin, p.stopLossPct)
	rec.BuyPrice = plan.Buy
	rec.SellPrice = plan.Sell
	rec.StopPrice = plan.Stop

	if onchain != nil {
		rec.OnChain = true
		rec.ChainID = onchain.ChainID
		rec.DexID = onchain.DexID
		rec.LiquidityUSD = onchain.LiquidityUSD
		rec.FDV = onchain.FDV
		rec.MarketCap = onchain.MarketCap
		rec.DexVolume24h = onchain.Volume24hUSD
		rec.Buys24h = onchain.Buys24h
		rec.Sells24h = onchain.Sells24h
	}

	if err := p.store.Save(ctx, rec); err != nil {
		p.logger.Warn("analiz kaydedilemedi", "symbol", coin.Symbol, "hata", err)
		return
	}
	p.logger.Debug("analiz veritabanina kaydedildi", "symbol", coin.Symbol, "id", rec.ID)
}

// notify, analiz sonucunu (varsa) bot servisine gonderir. notifier nil ise
// atlanir. Gonderim hatasi analiz akisini durdurmaz; yalnizca loglanir.
func (p *Pipeline) notify(ctx context.Context, coin binance.CoinData, result ollama.Analysis, onchain *dexscreener.OnChainData) {
	if p.notifier == nil {
		return
	}
	if p.filter != nil && !p.filter.AllowNotify(coin.Symbol, coin.ChangePct) {
		p.logger.Debug("bildirim filtrelendi",
			"symbol", coin.Symbol,
			"change_pct", round2(coin.ChangePct),
		)
		return
	}

	chainID, dexID := "", ""
	if onchain != nil {
		chainID, dexID = onchain.ChainID, onchain.DexID
	}

	if err := p.notifier.Notify(ctx, coin, result, chainID, dexID); err != nil {
		p.logger.Warn("bildirim gonderilemedi", "symbol", coin.Symbol, "hata", err)
		return
	}

	if p.filter != nil {
		p.filter.RecordNotify(coin.Symbol)
	}
}

func round2(f float64) float64 {
	return math.Round(f*100) / 100
}
