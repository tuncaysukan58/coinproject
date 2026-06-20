# Notification Bot (Node.js)

Go monitor servisinden gelen analiz sonuclarini Telegram'a anlik bildirim
olarak ileten hafif webhook servisi.

## Mimari

```
services/bot/
├── package.json
├── .env.example          # PORT, TELEGRAM_BOT_TOKEN, TELEGRAM_CHAT_ID, NOTIFY_MIN_SCORE
└── src/
    ├── index.js          # Express webhook: POST /notify, GET /health
    ├── telegram.js       # Telegram Bot API ince istemcisi (fetch)
    └── format.js         # Analiz -> okunabilir HTML mesaj
```

## Akis

```
Go monitor ──POST /notify──▶ [bot] ──sendMessage──▶ Telegram
                              └─ skor < NOTIFY_MIN_SCORE ise atlar
```

## Kurulum

```bash
cd services/bot
npm install
cp .env.example .env        # PowerShell: Copy-Item .env.example .env
# .env icine TELEGRAM_BOT_TOKEN ve TELEGRAM_CHAT_ID girin
npm start
```

## Token nasil alinir?

1. Telegram'da **@BotFather** ile yeni bot olusturun → `TELEGRAM_BOT_TOKEN`.
2. Bota bir mesaj atin, sonra **@userinfobot** veya
   `https://api.telegram.org/bot<TOKEN>/getUpdates` ile chat id'nizi bulun → `TELEGRAM_CHAT_ID`.

## Test

```bash
# Saglik kontrolu
curl http://localhost:3001/health

# Ornek bildirim
curl -X POST http://localhost:3001/notify -H "Content-Type: application/json" \
  -d '{"symbol":"BTCUSDT","score":88,"risk":"low","change_pct":7.5,"price":63000,"quote_vol":520000000,"summary":"Guclu hacim artisi."}'
```

## Guvenlik

`TELEGRAM_BOT_TOKEN` `.env` icinde tutulur, koda gomulmez, `.gitignore` ile repo disinda kalir.
