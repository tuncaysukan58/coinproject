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
  // Kripto fiyatlari cok kucuk olabilir; gereksiz sifirlari kirp.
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
    `🎯 Skor: <b>${score}/100</b>`,
    `${riskEmoji} Risk: <b>${escapeHtml(riskLabel)}</b>`,
  ];

  if (a.price != null) lines.push(`💵 Fiyat: <code>${formatPrice(a.price)}</code>`);
  if (a.quote_vol != null)
    lines.push(`💧 Hacim: <code>${formatVolume(a.quote_vol)} USDT</code>`);

  if (a.summary) {
    lines.push("", `📝 ${escapeHtml(a.summary)}`);
  }

  lines.push(
    "",
    `🔗 <a href="https://www.binance.com/en/trade/${encodeURIComponent(symbol)}">Binance'te aç</a>`
  );

  return lines.join("\n");
}
