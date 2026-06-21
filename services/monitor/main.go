// CryptoRadar - Monitor Service
//
// Bu servis Binance public WebSocket akisina baglanir, "miniTicker"
// verisini dinler ve normalize edilmis CoinData'yi konsola basar.
// Ilk asama hedefi: kararli, yeniden baglanabilen, asenkron bir veri akisi.
//
// Veri akisi:
//   Binance WS ─▶ fan-out ─┬─▶ analiz pipeline (anomali + Ollama)
//                          └─▶ fiyat alarmi izleyici (panel kurallari)
package main

import (
	"context"
	"os/signal"
	"sync"
	"syscall"

	"cryptoradar/monitor/internal/analyzer"
	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/dexscreener"
	"cryptoradar/monitor/internal/filter"
	"cryptoradar/monitor/internal/logger"
	"cryptoradar/monitor/internal/notifier"
	"cryptoradar/monitor/internal/ollama"
	"cryptoradar/monitor/internal/outcome"
	"cryptoradar/monitor/internal/pricealert"
	"cryptoradar/monitor/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// Logger henuz hazir degil; standart cikis yeterli.
		panic("yapilandirma yuklenemedi: " + err.Error())
	}

	log := logger.New(cfg.LogLevel)
	log.Info("CryptoRadar monitor servisi baslatiliyor",
		"stream", cfg.Binance.Stream,
		"endpoint", cfg.Binance.Endpoint(),
		"analysis_enabled", cfg.Analysis.Enabled,
		"ollama_model", cfg.Ollama.Model,
	)

	// SIGINT / SIGTERM yakalaninca context iptal edilir -> tum goroutine'ler
	// temiz kapanir (graceful shutdown).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Binance WS akisi.
	client := binance.NewClient(cfg.Binance, log)

	// PostgreSQL persistence (opsiyonel). DB kapali veya erisilemezse servis
	// veritabanisiz calismaya devam eder; analizler yalnizca loglanir.
	var store *storage.Store
	if cfg.Database.Enabled {
		s, err := storage.New(cfg.Database, log)
		if err != nil {
			log.Warn("veritabani baglantisi kurulamadi, persistence kapali", "hata", err)
		} else {
			store = s
			defer func() {
				if cerr := store.Close(); cerr != nil {
					log.Warn("veritabani kapatilirken hata", "hata", cerr)
				}
			}()
		}
	} else {
		log.Info("persistence kapali (DB_ENABLED=false)")
	}

	// Telegram bildirim istemcisi (opsiyonel). Kapaliysa nil birakilir.
	var notify *notifier.Client
	if cfg.Notify.Enabled {
		notify = notifier.NewClient(cfg.Notify, cfg.Filter)
		log.Info("Telegram bildirimi aktif", "url", cfg.Notify.URL)
	} else {
		log.Info("bildirim kapali (NOTIFY_ENABLED=false)")
	}

	gate := filter.New(cfg.Filter)
	log.Info("bildirim filtreleri",
		"watchlist_only", cfg.Filter.WatchlistOnly,
		"env_watchlist", len(cfg.Filter.WatchlistSymbols),
		"direction", cfg.Filter.Direction,
		"daily_limit", cfg.Filter.DailyNotifyLimit,
		"stop_loss_pct", cfg.Filter.StopLossPct,
	)

	// DexScreener on-chain zenginlestirme (opsiyonel).
	var dex *dexscreener.Client
	if cfg.Dex.Enabled {
		dex = dexscreener.NewClient(cfg.Dex)
		log.Info("DexScreener on-chain zenginlestirme aktif", "url", cfg.Dex.BaseURL)
	} else {
		log.Info("on-chain zenginlestirme kapali (DEX_ENABLED=false)")
	}

	// Ollama analiz pipeline'i: anomali adaylarini suzup llama3.1'e gonderir.
	ollamaClient := ollama.NewClient(cfg.Ollama)
	pipeline := analyzer.New(cfg.Analysis, cfg.Filter, gate, ollamaClient, store, notify, dex, log)

	if store != nil {
		go analyzer.RunWatchlistReloader(ctx, store, gate, cfg.Filter, log)
	}

	// Modeli onceden bellege yukle
	// Hata olursa servis yine de calisir; analizler o an basarisiz loglanir.
	if cfg.Analysis.Enabled {
		log.Info("Ollama modeli isitiliyor (ilk yukleme biraz surebilir)...", "model", cfg.Ollama.Model)
		if err := ollamaClient.Warmup(ctx); err != nil {
			log.Warn("model isitma basarisiz, analizler gecikebilir", "hata", err)
		} else {
			log.Info("model hazir, analiz pipeline'i aktif")
		}
	}

	// Baglanti dongusu ayri bir goroutine'de calisir; ana goroutine
	// pipeline uzerinden gelen veriyi tuketir. Asenkron veri akisi boyle saglanir.
	go client.Run(ctx)

	// Tek WS kanalini analiz pipeline ve fiyat alarmi izleyicisine dagit.
	pipeCh := make(chan binance.CoinData, 1024)
	alertCh := make(chan binance.CoinData, 1024)

	go func() {
		defer close(pipeCh)
		defer close(alertCh)
		for coin := range client.Updates() {
			select {
			case pipeCh <- coin:
			default:
			}
			select {
			case alertCh <- coin:
			default:
			}
		}
	}()

	var wg sync.WaitGroup

	if store != nil && cfg.Outcome.Enabled {
		evaluator := outcome.NewEvaluator(store, cfg.Outcome, cfg.Filter)
		wg.Add(1)
		go func() {
			defer wg.Done()
			log.Info("sinyal isabet takibi aktif",
				"eval_after", cfg.Outcome.EvalAfter,
				"window", cfg.Outcome.Window,
			)
			evaluator.Run(ctx, log)
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		pipeline.Run(ctx, pipeCh)
	}()

	// Fiyat alarmlari: DB + notify aktifken calisir.
	if store != nil && notify != nil {
		watcher := pricealert.New(store, notify, log)
		wg.Add(1)
		go func() {
			defer wg.Done()
			log.Info("fiyat alarmi izleyici aktif")
			watcher.Run(ctx, alertCh)
		}()
	} else {
		log.Info("fiyat alarmlari kapali (DB veya NOTIFY gerekli)")
		// alertCh'yi bosalt ki fan-out bloklamasin
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range alertCh {
			}
		}()
	}

	wg.Wait()

	log.Info("servis kapatildi, gule gule")
}
