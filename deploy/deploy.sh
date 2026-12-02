#!/usr/bin/env bash
# Mac'dan serverga: kodni ko'chiradi va update.sh ni ishga tushiradi.
#   ./deploy/deploy.sh root@SERVER_IP        (birinchi marta: keyin serverda bash /opt/safar/deploy/setup.sh)
# Parol bir marta so'raladi: bitta SSH ulanish qayta ishlatiladi (ControlMaster).
set -euo pipefail
HOST="${1:?Foydalanish: deploy/deploy.sh user@server}"
ROOT=$(cd "$(dirname "$0")/.." && pwd)
command -v rsync >/dev/null || { echo "rsync kerak (brew install rsync)"; exit 1; }

SOCK="$HOME/.ssh/safar-cm-%r@%h-%p"
mkdir -p "$HOME/.ssh"
SSH=(ssh -o ControlMaster=auto -o ControlPath="$SOCK" -o ControlPersist=120)
trap '"${SSH[@]}" -O exit "$HOST" >/dev/null 2>&1 || true' EXIT

echo "▸ Serverga ulanish ($HOST)..."
"${SSH[@]}" "$HOST" 'mkdir -p /opt/safar'

echo "▸ Fayllar ko'chirilmoqda..."
rsync -az --delete --chmod=Du=rwx,Dgo=rx,Fu=rw,Fgo=r -e "${SSH[*]}" \
  --exclude node_modules --exclude dist --exclude .git --exclude .dev-logs --exclude bin \
  --exclude '.env' --exclude '.env.local' --exclude 'deploy/.env' --exclude 'deploy/backups' --exclude '.DS_Store' \
  "$ROOT/back-echo-master" "$ROOT/mini-app-shablon" "$ROOT/deploy" "$ROOT/.dockerignore" "$HOST:/opt/safar/"

if "${SSH[@]}" "$HOST" 'test -f /opt/safar/deploy/.env'; then
  echo "▸ Yangilanmoqda..."
  "${SSH[@]}" "$HOST" 'bash /opt/safar/deploy/update.sh'
else
  echo
  echo "✓ Kod ko'chirildi. Birinchi sozlash uchun serverda:"
  echo "    ssh $HOST"
  echo "    bash /opt/safar/deploy/setup.sh"
fi
