# CryptoRadar

Erken asama kripto firsatlarini yakalamaya yonelik, kendi kullanima ozel
AI destekli analiz sistemi. Polyglot mikroservis mimarisi.

## Bilesenler

| Servis | Dil/Stack | Sorumluluk |
|--------|-----------|------------|
| `services/monitor` | Go | Binance WS, anomali, Ollama, PostgreSQL, bildirim |
| `backend` | Laravel + Filament | Panel, watchlist, fiyat alarmlari, dashboard |
| `services/bot` | Node.js | Telegram bildirim (R/R, stop, inline butonlar) |

## Veri Akisi

```
Binance WS -> [Go monitor] -> Ollama -> analiz JSON
                    |              |
                    |              +-> PostgreSQL -> Filament panel
                    |              +-> Node.js bot -> Telegram kanal
                    +-> Fiyat alarmi izleyici
```

## Docker ile otomatik calistirma (onerilen)

**Gereksinim:** Docker Desktop acik

```powershell
copy .env.docker.example .env
# .env -> TELEGRAM_BOT_TOKEN ve TELEGRAM_CHAT_ID doldur
docker compose up -d --build
```

veya:

```powershell
.\docker-up.ps1
```

Tum servisler `restart: unless-stopped` ile PC acilisinda otomatik kalkar.

| Adres | Aciklama |
|-------|----------|
| http://localhost:8000/admin | Filament panel |
| http://localhost:3001/health | Bot |
| http://localhost:11434 | Ollama (Docker icinde) |
| localhost:5433 | PostgreSQL |

**Panel:** `admin@cryptoradar.local` / `password`

**Ilk calistirma:** Ollama model indirimi 5-15 dk surebilir. Takip:
```powershell
docker compose logs -f ollama-init monitor
```

**Durdur:** `docker compose down`

## Manuel calistirma (gelistirme)

```bash
# 1) Postgres (docker veya yerel)
docker compose up -d postgres

# 2) Bot
cd services/bot && npm start

# 3) Monitor
cd services/monitor && go run .

# 4) Panel
cd backend && php artisan serve
```

## Yeni ozellikler

- **Telegram:** Alis/satis/stop, R/R orani, Binance + TradingView + DexScreener butonlari
- **Watchlist:** Filament'ten sembol ekle; `FILTER_WATCHLIST_ONLY=true` ile sadece onlari izle
- **Filtreler:** `dip` / `pump` / `both`, gunluk bildirim limiti
- **Dashboard:** Bugunku analizler, yuksek skorlar, aktif alarmlar, son sinyaller tablosu

## Guvenlik

API anahtarlari `.env` dosyalarinda tutulur, repoya commit edilmez.
# coinproject
