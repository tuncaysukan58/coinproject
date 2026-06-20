// Telegram Bot API ince istemcisi.

const TELEGRAM_API = "https://api.telegram.org";

export function createTelegram({ token, chatId }) {
  const configured = Boolean(token && chatId);

  async function sendMessage(text, { parseMode = "HTML", replyMarkup } = {}) {
    if (!configured) {
      throw new Error(
        "TELEGRAM_BOT_TOKEN / TELEGRAM_CHAT_ID tanimli degil (.env)"
      );
    }

    const body = {
      chat_id: chatId,
      text,
      parse_mode: parseMode,
      disable_web_page_preview: true,
    };

    if (replyMarkup) {
      body.reply_markup = replyMarkup;
    }

    const res = await fetch(`${TELEGRAM_API}/bot${token}/sendMessage`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

    if (!res.ok) {
      const errBody = await res.text();
      throw new Error(`Telegram ${res.status}: ${errBody}`);
    }
    return res.json();
  }

  return { sendMessage, configured };
}
