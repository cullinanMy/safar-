#!/usr/bin/env bash
# Bazaning nusxasini olib, bot orqali Telegram'ga yuboradi. Serverda nusxa QOLMAYDI.
#   Qabul qiluvchi: .env dagi BACKUP_CHAT_ID (bo'sh bo'lsa — ADMIN_TELEGRAM_IDS dagi birinchi admin).
#   Bot o'sha odamga avval /start yozilgan bo'lishi shart (Telegram qoidasi).
# Cron (har kecha 03:00):
#   0 3 * * * /opt/safar/deploy/backup.sh >> /var/log/safar-backup.log 2>&1
# Eslatma: haydovchi hujjatlari bazada shifrlangan — DOCS_ENCRYPTION_KEY ni alohida saqlang.
set -euo pipefail
cd "$(dirname "$0")"

env_get() { { grep -E "^$1=" .env || true; } | tail -1 | cut -d= -f2- | tr -d '\r'; }
TOKEN=$(env_get TELEGRAM_BOT_TOKEN)
CHAT=$(env_get BACKUP_CHAT_ID)
[ -n "$CHAT" ] || CHAT=$(env_get ADMIN_TELEGRAM_IDS | cut -d, -f1 | tr -d ' ')
DOMAIN=$(env_get DOMAIN)
[ -n "$TOKEN" ] && [ -n "$CHAT" ] || { echo "$(date -Is) ✗ TELEGRAM_BOT_TOKEN yoki BACKUP_CHAT_ID/ADMIN_TELEGRAM_IDS yo'q"; exit 1; }

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
chmod 700 "$TMP"
FILE="$TMP/safar-$(date +%F_%H%M).sql.gz"

# Nusxa (custom emas, oddiy SQL + gzip: psql bilan tiklanadi)
docker compose exec -T postgres pg_dump -U safar --no-owner safar | gzip -9 > "$FILE"
SIZE=$(stat -c %s "$FILE")
HUMAN=$(du -h "$FILE" | cut -f1)

# Bot 50 MB gacha fayl yubora oladi
if [ "$SIZE" -gt $((49 * 1024 * 1024)) ]; then
  curl -fsS -m 30 "https://api.telegram.org/bot$TOKEN/sendMessage" \
    --data-urlencode chat_id="$CHAT" \
    --data-urlencode text="⚠️ Safar backup $HUMAN — 50 MB dan katta, Telegram orqali yuborib bo'lmaydi. Boshqa joyga saqlashni sozlash kerak." >/dev/null
  echo "$(date -Is) ✗ juda katta: $HUMAN"; exit 1
fi

USERS=$(docker compose exec -T postgres psql -U safar -d safar -tAc "select count(*) from profiles" | tr -d '[:space:]')
LISTINGS=$(docker compose exec -T postgres psql -U safar -d safar -tAc "select count(*) from listings" | tr -d '[:space:]')
CAPTION="🗄 Safar backup · $(date '+%Y-%m-%d %H:%M')
$DOMAIN · $HUMAN
👤 $USERS foydalanuvçi · 📋 $LISTINGS eʼlon

Tiklaş: gunzip -c fayl.sql.gz | docker compose exec -T postgres psql -U safar -d safar"

RESP=$(curl -sS -m 120 "https://api.telegram.org/bot$TOKEN/sendDocument" \
  -F chat_id="$CHAT" \
  -F document=@"$FILE" \
  -F caption="$CAPTION" \
  -F disable_notification=true)

if echo "$RESP" | grep -q '"ok":true'; then
  echo "$(date -Is) ✓ yuborildi $HUMAN → $CHAT"
else
  echo "$(date -Is) ✗ Telegram xatosi: $(echo "$RESP" | head -c 300)"
  exit 1
fi
