#!/bin/sh
set -e

echo "[monitor] Postgres bekleniyor..."
until nc -z postgres 5432 2>/dev/null; do
  sleep 2
done

echo "[monitor] Bot bekleniyor..."
until wget -qO- http://bot:3001/health >/dev/null 2>&1; do
  sleep 2
done

echo "[monitor] Ollama bekleniyor..."
until wget -qO- http://ollama:11434/api/tags >/dev/null 2>&1; do
  sleep 3
done

echo "[monitor] Baslatiliyor..."
exec ./monitor
