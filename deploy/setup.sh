#!/usr/bin/env bash
# Birinchi marta serverda: Docker o'rnatadi, .env yaratadi, hammasini ko'taradi.
#   ssh root@SERVER 'bash -s' < deploy/setup.sh   (yoki serverda: bash deploy/setup.sh)
# Oldin: loyiha papkasi serverda /opt/safar da bo'lsin (deploy.sh shunday ko'chiradi).
set -euo pipefail
cd "$(dirname "$0")"

say() { printf '\033[1;33m▸ %s\033[0m\n' "$*"; }

if ! command -v docker >/dev/null; then
  say "Docker o'rnatilmoqda..."
  curl -fsSL https://get.docker.com | sh
fi
docker compose version >/dev/null 2>&1 || { echo "docker compose topilmadi"; exit 1; }

if [ ! -f .env ]; then
  cp .env.production.example .env
  say ".env yaratildi — quyidagilarni to'ldiring:"
fi
# Bo'sh sirlarni yaratamiz
fill() { # fill KEY generator
  if ! grep -qE "^$1=.+" .env; then
    val=$(eval "$2")
    if grep -qE "^$1=" .env; then sed -i "s|^$1=.*|$1=$val|" .env; else echo "$1=$val" >> .env; fi
    say "$1 yaratildi"
  fi
}
fill POSTGRES_PASSWORD "openssl rand -hex 24"
fill AUTH_SIGNING_KEY "openssl rand -hex 32"
fill DOCS_ENCRYPTION_KEY "openssl rand -hex 32"
chmod 600 .env

missing=0
for k in DOMAIN TELEGRAM_BOT_TOKEN TELEGRAM_BOT_USERNAME ADMIN_TELEGRAM_IDS; do
  v=$(grep -E "^$k=" .env | cut -d= -f2-)
  if [ -z "$v" ] || [ "$v" = "safar.example.uz" ]; then echo "  ✗ $k to'ldirilmagan (.env)"; missing=1; fi
done
if [ "$missing" = 1 ]; then
  echo; echo "nano $(pwd)/.env  — to'ldirib, qayta ishga tushiring: bash setup.sh"; exit 1
fi

say "Yig'ilmoqda va ishga tushirilmoqda (birinchi marta 3–5 daqiqa)..."
docker compose up -d --build --remove-orphans
say "Holat:"
docker compose ps
DOMAIN=$(grep -E '^DOMAIN=' .env | cut -d= -f2)
say "Tekshiruv: https://$DOMAIN/healthz  (sertifikat olinishi 1 daqiqagacha)"
for i in $(seq 1 30); do
  if curl -fsS "https://$DOMAIN/healthz" >/dev/null 2>&1; then say "✓ https://$DOMAIN ishlayapti"; break; fi
  sleep 3
done
say "Loglar: docker compose logs -f api bot web"
say "Endi @BotFather: /setmenubutton → https://$DOMAIN  va  /newapp (yoki /myapps) → Web App URL: https://$DOMAIN"
