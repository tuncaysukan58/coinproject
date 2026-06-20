#!/bin/sh
# Ilk calistirmada Ollama modelini indirir (tek seferlik).
set -e

MODEL="${OLLAMA_MODEL:-llama3.2:3b}"
HOST="${OLLAMA_HOST:-http://ollama:11434}"

echo "[ollama-init] Ollama API bekleniyor: $HOST"
until wget -qO- "${HOST}/api/tags" >/dev/null 2>&1; do
  sleep 3
done

echo "[ollama-init] Model kontrol: $MODEL"
if wget -qO- "${HOST}/api/tags" 2>/dev/null | grep -q "$MODEL"; then
  echo "[ollama-init] Model zaten yuklu: $MODEL"
  exit 0
fi

echo "[ollama-init] Model indiriliyor (ilk sefer uzun surebilir): $MODEL"
wget -qO- --post-data="{\"name\":\"${MODEL}\"}" \
  --header="Content-Type: application/json" \
  "${HOST}/api/pull" || true

# Pull stream uzun surer; model listesinde gorunene kadar bekle
echo "[ollama-init] Model yuklenmesi bekleniyor..."
for i in $(seq 1 120); do
  if wget -qO- "${HOST}/api/tags" 2>/dev/null | grep -q "$MODEL"; then
    echo "[ollama-init] Model hazir: $MODEL"
    exit 0
  fi
  sleep 10
done

echo "[ollama-init] UYARI: Model zamaninda yuklenemedi; monitor yine de baslayacak"
exit 0
