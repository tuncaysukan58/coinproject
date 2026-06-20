// Telegram Bot API ince istemcisi. Sadece mesaj gondermeye odaklanir
// (harici bagimlilik yok; Node'un yerlesik fetch'i kullanilir).

const TELEGRAM_API = "https://api.telegram.org";

export function createTelegram({ token, chatId }) {
  const configured = Boolean(token && chatId);

  async function sendMessage(text, { parseMode = "HTML" } = {}) {
    if (!configured) {
      throw new Error(
        "TELEGRAM_BOT_TOKEN / TELEGRAM_CHAT_ID tanimli degil (.env)"
      );
    }

    const res = await fetch(`${TELEGRAM_API}/bot${token}/sendMessage`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        chat_id: chatId,
        text,
        parse_mode: parseMode,
        disable_web_page_preview: true,
      }),
    });

    if (!res.ok) {
      const body = await res.text();
      throw new Error(`Telegram ${res.status}: ${body}`);
    }
    return res.json();
  }

  return { sendMessage, configured };
}
