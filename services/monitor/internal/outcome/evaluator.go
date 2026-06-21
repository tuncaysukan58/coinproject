// Package outcome, gecmis sinyallerin tutup tutmadigini Binance kline verisiyle olcer.
package outcome

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/storage"
)

type kline struct {
	OpenTime time.Time
	High     float64
	Low      float64
}

// Evaluator, periyodik olarak bekleyen sinyalleri degerlendirir.
type Evaluator struct {
	store  *storage.Store
	cfg    config.OutcomeConfig
	filter config.FilterConfig
	client *http.Client
}

func NewEvaluator(store *storage.Store, cfg config.OutcomeConfig, filter config.FilterConfig) *Evaluator {
	return &Evaluator{
		store:  store,
		cfg:    cfg,
		filter: filter,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

// Run, ctx iptal edilene kadar degerlendirme dongusunu calistirir.
func (e *Evaluator) Run(ctx context.Context, log *slog.Logger) {
	if !e.cfg.Enabled || e.store == nil {
		return
	}

	evaluate := func() {
		cutoff := time.Now().Add(-e.cfg.EvalAfter)
		rows, err := e.store.ListPendingOutcomes(ctx, cutoff, e.cfg.BatchSize)
		if err != nil {
			log.Warn("sinyal sonuclari okunamadi", "hata", err)
			return
		}
		for _, rec := range rows {
			e.evaluateOne(ctx, rec, log)
		}
	}

	evaluate()
	ticker := time.NewTicker(e.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			evaluate()
		}
	}
}

func (e *Evaluator) evaluateOne(ctx context.Context, rec storage.AnalysisRecord, log *slog.Logger) {
	buy, sell, stop := rec.BuyPrice, rec.SellPrice, rec.StopPrice
	if buy <= 0 || sell <= 0 || stop <= 0 {
		plan := binance.BuildTradePlan(binance.CoinData{
			Price:     rec.Price,
			ChangePct: rec.ChangePct,
			Low:       rec.Price * 0.98,
			High:      rec.Price * 1.02,
			Open:      rec.Price * (1 + rec.ChangePct/100),
		}, e.filter.StopLossPct)
		buy, sell, stop = plan.Buy, plan.Sell, plan.Stop
	}

	windowEnd := rec.CreatedAt.Add(e.cfg.Window)
	now := time.Now()

	if now.Before(windowEnd) {
		// Pencere devam ediyor: sadece erken stop/win kontrolu
		outcome, note, profit := e.checkKlines(ctx, rec.Symbol, rec.CreatedAt, now, buy, sell, stop)
		if outcome == storage.OutcomePending {
			return
		}
		if err := e.store.UpdateOutcome(ctx, rec.ID, outcome, note, profit, buy, sell, stop); err != nil {
			return
		}
		log.Info("sinyal sonucu",
			"symbol", rec.Symbol,
			"outcome", outcome,
			"note", note,
		)
		return
	}

	// Pencere kapandi
	outcome, note, profit := e.checkKlines(ctx, rec.Symbol, rec.CreatedAt, windowEnd, buy, sell, stop)
	if outcome == storage.OutcomePending {
		outcome = storage.OutcomeExpired
		note = fmt.Sprintf("%s pencerede hedef (%.8f) ve stop (%.8f) tetiklenmedi", e.cfg.Window, sell, stop)
		profit = 0
	}

	_ = e.store.UpdateOutcome(ctx, rec.ID, outcome, note, profit, buy, sell, stop)
	log.Info("sinyal sonucu",
		"symbol", rec.Symbol,
		"outcome", outcome,
		"note", note,
	)
}

func (e *Evaluator) checkKlines(ctx context.Context, symbol string, from, to time.Time, buy, sell, stop float64) (outcome, note string, profitPct float64) {
	klines, err := e.fetchKlines(ctx, symbol, from, to)
	if err != nil || len(klines) == 0 {
		return storage.OutcomePending, "", 0
	}

	for _, k := range klines {
		if stop > 0 && k.Low <= stop {
			lossPct := (stop - buy) / buy * 100
			return storage.OutcomeLoss,
				fmt.Sprintf("Stop %.8f tetiklendi (%.2f%%)", stop, lossPct),
				lossPct
		}
		if sell > 0 && k.High >= sell {
			p := (sell - buy) / buy * 100
			return storage.OutcomeWin,
				fmt.Sprintf("Satis hedefi %.8f tuttu (+%.2f%%)", sell, p),
				p
		}
	}
	return storage.OutcomePending, "", 0
}

func (e *Evaluator) fetchKlines(ctx context.Context, symbol string, from, to time.Time) ([]kline, error) {
	base := strings.TrimRight(e.cfg.BinanceREST, "/")
	q := url.Values{}
	q.Set("symbol", strings.ToUpper(symbol))
	q.Set("interval", "15m")
	q.Set("startTime", strconv.FormatInt(from.UnixMilli(), 10))
	q.Set("endTime", strconv.FormatInt(to.UnixMilli(), 10))
	q.Set("limit", "1000")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v3/klines?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}

	res, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 256))
		return nil, fmt.Errorf("binance klines %d: %s", res.StatusCode, string(b))
	}

	var raw [][]json.RawMessage
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return nil, err
	}

	out := make([]kline, 0, len(raw))
	for _, r := range raw {
		if len(r) < 5 {
			continue
		}
		ts, _ := strconv.ParseInt(strings.Trim(string(r[0]), `"`), 10, 64)
		high, _ := strconv.ParseFloat(strings.Trim(string(r[2]), `"`), 64)
		low, _ := strconv.ParseFloat(strings.Trim(string(r[3]), `"`), 64)
		out = append(out, kline{
			OpenTime: time.UnixMilli(ts),
			High:     high,
			Low:      low,
		})
	}
	return out, nil
}
