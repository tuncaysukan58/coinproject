/**
 * Kanal chat ID bulucu.
 *
 * RawDataBot gibi botlar iletmede sizin kisisel chat ID'nizi dondurur;
 * bu script Telegram API'deki channel_post / forward_origin alanlarini okur.
 *
 * Kullanim:
 *   1. Botu kanala yonetici yap (Mesaj gonder yetkisi acik)
 *   2. Kanala "test" yaz
 *   3. npm run channel-id
 */

import "dotenv/config";

const token = process.env.TELEGRAM_BOT_TOKEN;
if (!token) {
  console.error("TELEGRAM_BOT_TOKEN .env icinde tanimli degil.");
  process.exit(1);
}

const res = await fetch(
  `https://api.telegram.org/bot${token}/getUpdates?limit=50&allowed_updates=${encodeURIComponent(JSON.stringify(["message", "channel_post", "edited_channel_post"]))}`
);

if (!res.ok) {
  console.error(`Telegram API hata: ${res.status} ${await res.text()}`);
  process.exit(1);
}

const data = await res.json();
if (!data.ok) {
  console.error("Telegram yaniti ok=false:", data);
  process.exit(1);
}

const channels = new Map();

function addChannel(id, title, source) {
  if (id == null) return;
  const key = String(id);
  if (!channels.has(key)) {
    channels.set(key, { id: key, title: title || "?", sources: new Set() });
  }
  channels.get(key).sources.add(source);
  if (title && channels.get(key).title === "?") {
    channels.get(key).title = title;
  }
}

for (const update of data.result ?? []) {
  const post = update.channel_post ?? update.edited_channel_post;
  if (post?.chat) {
    addChannel(post.chat.id, post.chat.title, "channel_post");
  }

  const msg = update.message;
  if (!msg) continue;

  const origin = msg.forward_origin;
  if (origin?.type === "channel" && origin.chat) {
    addChannel(origin.chat.id, origin.chat.title, "forward_origin");
  }

  // Eski API alanlari (bazi istemciler hala gonderir)
  if (msg.forward_from_chat?.type === "channel") {
    addChannel(msg.forward_from_chat.id, msg.forward_from_chat.title, "forward_from_chat");
  }
}

if (channels.size === 0) {
  console.log("");
  console.log("Kanal ID bulunamadi.");
  console.log("");
  console.log("Su adimlari dene:");
  console.log("  1. Bot kanalda yonetici mi? (Mesaj gonder: acik)");
  console.log("  2. 'Ares Reis :)' kanalina yeni bir mesaj yaz (ornegin: test2)");
  console.log("  3. Tekrar calistir: npm run channel-id");
  console.log("");
  console.log("Not: RawDataBot iletmede SENIN ID'ni gosterir (-100 degil).");
  console.log("     Bu script dogru kanal ID'sini API'den okur.");
  process.exit(0);
}

console.log("");
console.log("Bulunan kanal(lar):");
console.log("");

for (const ch of channels.values()) {
  console.log(`  Kanal : ${ch.title}`);
  console.log(`  ID    : ${ch.id}`);
  console.log(`  Kaynak: ${[...ch.sources].join(", ")}`);
  console.log("");
  console.log(`  .env satiri:`);
  console.log(`  TELEGRAM_CHAT_ID=${ch.id}`);
  console.log("");
}
