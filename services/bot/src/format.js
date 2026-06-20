// Analiz sonucunu okunabilir bir Telegram mesajina (HTML) cevirir.

const RISK_TR = { low: "Düşük", medium: "Orta", high: "Yüksek" };
const RISK_EMOJI = { low: "🟢", medium: "🟡", high: "🔴" };

function escapeHtml(value = "") {
  return String(value)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

function formatPrice(price) {
  const n = Number(price);
  if (!Number.isFinite(n)) return "-";
  return n.toFixed(8).replace(/\.?0+$/, "");
}

function formatVolume(vol) {
  const n = Number(vol);
  if (!Number.isFinite(n)) return "-";
  if (n >= 1e9) return (n / 1e9).toFixed(2) + "B";
  if (n >= 1e6) return (n / 1e6).toFixed(2) + "M";
  if (n >= 1e3) return (n / 1e3).toFixed(2) + "K";
  return n.toFixed(2);
}

function formatPct(n) {
  const v = Number(n);
  if (!Number.isFinite(v)) return "-";
  const sign = v >= 0 ? "+" : "";
  return `${sign}${v.toFixed(2)}%`;
}

function baseAsset(symbol) {
  const s = String(symbol || "").toUpperCase();
  const quotes = ["FDUSD", "USDC", "USDT", "TRY", "BTC", "ETH", "BNB"];
  for (const q of quotes) {
    if (s.endsWith(q) && s.length > q.length) {
      return s.slice(0, -q.length);
    }
  }
  return s;
}

export function formatAnalysis(a) {
  const symbol = String(a.symbol || "").toUpperCase();
  const score = Number(a.score ?? 0);
  const risk = String(a.risk ?? "medium").toLowerCase();
  const change = Number(a.change_pct ?? 0);

  const arrow = change >= 0 ? "📈" : "📉";
  const sign = change >= 0 ? "+" : "";
  const riskEmoji = RISK_EMOJI[risk] || "⚪";
  const riskLabel = RISK_TR[risk] || risk;

  const lines = [
    `🚨 <b>${escapeHtml(symbol)}</b>  ${arrow} ${sign}${change.toFixed(2)}%`,
    "",
    `🎯 Skor: <b>${score}/100</b>  ${riskEmoji} Risk: <b>${escapeHtml(riskLabel)}</b>`,
  ];

  if (a.price != null) {
    lines.push(`💵 Anlık: <code>${formatPrice(a.price)}</code>`);
  }

  const buy = Number(a.buy_price ?? 0);
  const sell = Number(a.sell_price ?? 0);
  const stop = Number(a.stop_price ?? 0);

  if (buy > 0 && sell > 0) {
    lines.push(`🟢 Alış: <code>${formatPrice(buy)}</code>`);
    lines.push(`🔴 Satış: <code>${formatPrice(sell)}</code>`);
    if (a.profit_pct != null) {
      lines.push(`📈 Hedef kâr: <b>${formatPct(a.profit_pct)}</b>`);
    }
  }

  if (stop > 0) {
    lines.push(`🛑 Stop: <code>${formatPrice(stop)}</code>`);
    if (a.risk_pct != null) {
      const rr = Number(a.reward_risk ?? 0);
      const rrText = rr > 0 ? `  |  R/R: <b>1:${rr.toFixed(1)}</b>` : "";
      lines.push(`⚖️ Risk: <b>${formatPct(a.risk_pct)}</b>${rrText}`);
    }
  }

  if (a.quote_vol != null) {
    lines.push(`💧 Hacim: <code>${formatVolume(a.quote_vol)} USDT</code>`);
  }

  if (a.summary) {
    lines.push("", `📝 ${escapeHtml(a.summary)}`);
  }

  lines.push("", `⚠️ <i>Otomatik emir yok — karar senin.</i>`);

  return lines.join("\n");
}

export function buildAnalysisKeyboard(a) {
  const symbol = String(a.symbol || "").toUpperCase();
  const base = baseAsset(symbol);

  const rows = [
    [
      {
        text: "📊 Binance",
        url: `https://www.binance.com/en/trade/${encodeURIComponent(symbol)}`,
      },
      {
        text: "📈 TradingView",
        url: `https://www.tradingview.com/chart/?symbol=BINANCE:${encodeURIComponent(symbol)}`,
      },
    ],
  ];

  if (a.chain_id) {
    rows.push([
      {
        text: "🔗 DexScreener",
        url: `https://dexscreener.com/${encodeURIComponent(a.chain_id)}/${encodeURIComponent(base)}`,
      },
    ]);
  } else {
    rows.push([
      {
        text: "🔍 DexScreener",
        url: `https://dexscreener.com/search?q=${encodeURIComponent(base)}`,
      },
    ]);
  }

  return { inline_keyboard: rows };
}

export function formatPriceAlert(a) {
  const symbol = String(a.symbol || "").toUpperCase();
  const side = String(a.side || "buy").toLowerCase();
  const trigger = Number(a.trigger_price ?? 0);
  const current = Number(a.current_price ?? 0);

  const isBuy = side === "buy";
  const emoji = isBuy ? "🟢" : "🔴";
  const action = isBuy ? "AL" : "SAT";
  const cond = isBuy ? "≤" : "≥";

  const lines = [
    `⏰ <b>Fiyat Alarmı Tetiklendi</b>`,
    "",
    `${emoji} <b>${escapeHtml(symbol)}</b> — <b>${action}</b> sinyali`,
    "",
    `🎯 Hedef: <code>${formatPrice(trigger)}</code> (${cond})`,
    `💵 Anlık: <code>${formatPrice(current)}</code>`,
  ];

  if (a.note) {
    lines.push("", `📝 ${escapeHtml(a.note)}`);
  }

  lines.push(
    "",
    `⚠️ Otomatik emir yok — karar senin.`,
    `🔗 <a href="https://www.binance.com/en/trade/${encodeURIComponent(symbol)}">Binance'te aç</a>`
  );

  return lines.join("\n");
}
