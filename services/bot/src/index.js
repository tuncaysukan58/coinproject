// CryptoRadar - Notification Bot
//
// Go monitor servisinden gelen analiz sonuclarini bir HTTP webhook
// (/notify) ile alir, suzer ve Telegram'a anlik bildirim olarak gonderir.

import "dotenv/config";
import express from "express";
import { createTelegram } from "./telegram.js";
import { formatAnalysis } from "./format.js";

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
  const analysis = req.body;

  if (!analysis || !analysis.symbol) {
    return res.status(400).json({ error: "symbol alani zorunlu" });
  }

  const score = Number(analysis.score ?? 0);
  if (score < MIN_SCORE) {
    return res.json({ skipped: true, reason: `skor ${score} < esik ${MIN_SCORE}` });
  }

  try {
    await telegram.sendMessage(formatAnalysis(analysis));
    console.log(`[notify] gonderildi: ${analysis.symbol} (skor ${score})`);
    return res.json({ sent: true });
  } catch (err) {
    console.error(`[notify] hata (${analysis.symbol}):`, err.message);
    return res.status(502).json({ error: err.message });
  }
});

app.listen(PORT, () => {
  console.log(`[bot] dinleniyor :${PORT}  | telegram=${telegram.configured ? "hazir" : "YAPILANDIRILMADI"} | min_score=${MIN_SCORE}`);
  if (!telegram.configured) {
    console.warn("[bot] UYARI: TELEGRAM_BOT_TOKEN / TELEGRAM_CHAT_ID eksik; mesajlar gonderilemeyecek.");
  }
});
