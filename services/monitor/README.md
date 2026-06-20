# Monitor Service (Go)

Binance public WebSocket akisini dinleyen, piyasa anomalilerini tespit edecek
olan cekirdek mikroservis. Ilk asamada `!miniTicker@arr` stream'ini dinleyip
normalize `CoinData` olarak konsola basar.

## Mimari

```
services/monitor/
├── main.go                     # Entry point + graceful shutdown
├── go.mod
├── .env.example                # Ortam degiskeni sablonu (kopyalayip .env yapin)
└── internal/
    ├── config/  config.go      # .env -> tipli Config
    ├── binance/
    │   ├── types.go            # miniTickerRaw (ham) + CoinData (normalize)
    │   └── client.go           # WS baglanti + retry/backoff + goroutine akisi
    └── logger/  logger.go      # slog tabanli structured logger
```

## Calistirma

```bash
cd services/monitor
cp .env.example .env      # Windows PowerShell: Copy-Item .env.example .env
go mod tidy
go run .
```

Cikti olarak her tick icin sembol, fiyat, % degisim ve hacim loglanir.
Durdurmak icin `Ctrl+C` (graceful shutdown).

## Yol Haritasi

- [ ] `AnalyzeCoin`: Ollama (llama3.1) ile HTTP analizi
- [ ] Anomali tespiti (ani hacim / fiyat sicramasi)
- [ ] Laravel API'ye POST + PostgreSQL persistence (gorm)
- [ ] DexScreener on-chain veri (liquidity / holders) entegrasyonu

## Guvenlik

API anahtarlari **asla** koda gomulmez; tum gizli degerler `.env` dosyasindan
okunur ve `.gitignore` ile repo disinda tutulur.
