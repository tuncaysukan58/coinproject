# CryptoRadar

Erken asama kripto firsatlarini yakalamaya yonelik, kendi kullanima ozel
AI destekli analiz sistemi. Polyglot mikroservis mimarisi.

## Bilesenler

| Servis | Dil/Stack | Sorumluluk |
|--------|-----------|------------|
| `services/monitor` | Go | Binance WS'ten canli veri, anomali tespiti, Ollama analizi |
| `backend` | Laravel + Filament + PostgreSQL | Analiz persistence + gorsellestirme paneli |
| `services/bot` | Node.js | Telegram anlik bildirim |

## Veri Akisi

```
Binance WS ─▶ [Go monitor] ─▶ Ollama (llama3.1) ─▶ analiz (JSON)
                                   │
                                   ├─▶ Laravel API ─▶ PostgreSQL ─▶ Filament panel
                                   └─▶ Node.js bot ─▶ Telegram
```

## Baslangic

Su an aktif olan tek calisir servis Go monitor'dur:

```bash
cd services/monitor
cp .env.example .env
go mod tidy
go run .
```

## Guvenlik Ilkesi

Tum API anahtarlari ve gizli degerler servis bazinda `.env` dosyalarinda
tutulur, koda **asla** gomulmez ve `.gitignore` ile repo disinda kalir.
