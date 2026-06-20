// CryptoRadar - Notification Bot
//
// Go monitor servisinden gelen analiz sonuclarini bir HTTP webhook
// (/notify) ile alir, suzer ve Telegram'a anlik bildirim olarak gonderir.

import "dotenv/config";
import express from "express";
import { createTelegram } from "./telegram.js";
import { formatAnalysis, formatPriceAlert, buildAnalysisKeyboard } from "./format.js";

const PORT = Number(process.env.PORT || 3001);
const MIN_SCORE = Number(process.env.NOTIFY_MIN_SCORE || 0);

const telegram = createTelegram({
  token: process.env.TELEGRAM_BOT_TOKEN,
  chatId: process.env.TELEGRAM_CHAT_ID,
});

const app = express();
app.use(express.json());

app.get("/health", (_req, res) => {
  res.json({ status: "ok", telegram: telegram.configured, min_score: MIN_SCORE });
});

app.post("/notify", async (req, res) => {
  const body = req.body;

  if (!body || !body.symbol) {
    return res.status(400).json({ error: "symbol alani zorunlu" });
  }

  // Fiyat alarmi: skor filtresi uygulanmaz.
  if (body.type === "price_alert") {
    try {
      await telegram.sendMessage(formatPriceAlert(body));
      console.log(`[alert] gonderildi: ${body.symbol} ${body.side} @ ${body.current_price}`);
      return res.json({ sent: true });
    } catch (err) {
      console.error(`[alert] hata (${body.symbol}):`, err.message);
      return res.status(502).json({ error: err.message });
    }
  }

  const score = Number(body.score ?? 0);
  if (score < MIN_SCORE) {
    return res.json({ skipped: true, reason: `skor ${score} < esik ${MIN_SCORE}` });
  }

  try {
    await telegram.sendMessage(formatAnalysis(body), {
      replyMarkup: buildAnalysisKeyboard(body),
    });
    console.log(`[notify] gonderildi: ${body.symbol} (skor ${score})`);
    return res.json({ sent: true });
  } catch (err) {
    console.error(`[notify] hata (${body.symbol}):`, err.message);
    return res.status(502).json({ error: err.message });
  }
});

app.listen(PORT, () => {
  console.log(`[bot] dinleniyor :${PORT}  | telegram=${telegram.configured ? "hazir" : "YAPILANDIRILMADI"} | min_score=${MIN_SCORE}`);
  if (!telegram.configured) {
    console.warn("[bot] UYARI: TELEGRAM_BOT_TOKEN / TELEGRAM_CHAT_ID eksik; mesajlar gonderilemeyecek.");
  }
});
