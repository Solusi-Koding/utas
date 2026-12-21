#!/bin/sh
set -eu
cd /app
mkdir -p storage

[ -f .env ] || cp .env.example .env
[ -n "$(grep '^APP_KEY=base64:' .env || true)" ] || [ -n "${APP_KEY:-}" ] || ./utas key:generate

./utas migrate --force
./utas db:seed --force

exec ./utas serve --host 0.0.0.0 --port "$PORT"
