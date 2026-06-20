// CryptoRadar - Monitor Service
//
// Bu servis Binance public WebSocket akisina baglanir, "miniTicker"
// verisini dinler ve normalize edilmis CoinData'yi konsola basar.
// Ilk asama hedefi: kararli, yeniden baglanabilen, asenkron bir veri akisi.
//
// Veri akisi:
//   Binance WS ─▶ CoinData kanali ─▶ analiz pipeline (anomali gate)
//                                      └─▶ Ollama (llama3.1) ─▶ Analysis
//
// Sonraki asamalar (yol haritasi):
//   - Laravel API'ye POST + PostgreSQL persistence (gorm)
//   - Telegram bildirimi (Node.js bot)
//   - DexScreener on-chain veri (liquidity/holders)
package main

import (
	"context"
	"os/signal"
	"syscall"

	"cryptoradar/monitor/internal/analyzer"
	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/dexscreener"
	"cryptoradar/monitor/internal/logger"
	"cryptoradar/monitor/internal/notifier"
	"cryptoradar/monitor/internal/ollama"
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
		notify = notifier.NewClient(cfg.Notify)
		log.Info("Telegram bildirimi aktif", "url", cfg.Notify.URL)
	} else {
		log.Info("bildirim kapali (NOTIFY_ENABLED=false)")
	}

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
	pipeline := analyzer.New(cfg.Analysis, ollamaClient, store, notify, dex, log)

	// Modeli onceden bellege yukle (soguk start'i ilk analizden once yapariz).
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

	// Pipeline, WS Updates() kanalini dinler; ctx iptalinde devam eden
	// analizleri bekleyip (drain) doner.
	pipeline.Run(ctx, client.Updates())

	log.Info("servis kapatildi, gule gule")
}
