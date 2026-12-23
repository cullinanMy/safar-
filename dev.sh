#!/usr/bin/env bash
# Safar — hammasini bitta buyruq bilan local ishga tushirish:
#   Postgres (docker) -> Mini App (vite) -> Cloudflare tunnel -> API -> bot
# Tunnel manzili avtomatik topiladi va API/botga beriladi (.env ni tahrirlash shart emas).
# To'xtatish: Ctrl+C — hammasi birga yopiladi.
#
# Kerak: docker, go, node/npm, cloudflared (brew install cloudflared)
#
#   ./dev.sh         — Mini App tayyor build sifatida (tez ochiladi, Telegram uchun tavsiya)
#   ./dev.sh --hot   — vite dev server: kod o'zgarsa darhol yangilanadi (tunnel orqali sekinroq)
#   ./dev.sh --seed  — bazaga demo haydovçi/yölovçi va eʼlonlar qöşadi (frontni tekşiriş uçun)
#   ./dev.sh --seed-clear — demo maʼlumotlarni öçiradi
#   (bayroqlarni birga yozsa böladi: ./dev.sh --hot --seed)
set -euo pipefail

HOT=false
SEED=""
for arg in "$@"; do
  case "$arg" in
    --hot) HOT=true ;;
    --seed) SEED=add ;;
    --seed-clear) SEED=clear ;;
    *) printf "Nomaʼlum bayroq: %s (bor: --hot, --seed, --seed-clear)\n" "$arg"; exit 1 ;;
  esac
done

ROOT="$(cd "$(dirname "$0")" && pwd)"
BACK="$ROOT/back-echo-master"
FRONT="$ROOT/mini-app-shablon"
LOGS="$ROOT/.dev-logs"
mkdir -p "$LOGS"
rm -f "$LOGS"/app.log "$LOGS"/api.log "$LOGS"/bot.log "$LOGS"/status.log

say()  { printf '\033[1;32m▸ %s\033[0m\n' "$*"; }
fail() { printf '\033[1;31m✗ %s\033[0m\n' "$*" >&2; exit 1; }

# Har bir jarayon chiqishini [nom] bilan belgilab ko'rsatadi
# va .dev-logs/<nom>.log ga ham yozadi (muammo bo'lsa keyin o'qish uchun)
prefix() { awk -v p="$1" -v f="$LOGS/$2.log" '{ print p $0; print $0 >> f; fflush(); fflush(f) }'; }

cleanup() {
  trap - EXIT INT TERM
  say "To'xtatilmoqda... (Postgres docker'da ishlab qoladi: docker compose stop)"
  # Butun jarayonlar guruhini (vite, tunnel, api, bot) yopadi
  kill 0 2>/dev/null || true
}
trap cleanup EXIT INT TERM

# --- Tekshiruvlar ------------------------------------------------------------
for cmd in docker go npm cloudflared; do
  command -v "$cmd" >/dev/null 2>&1 || fail "$cmd topilmadi. O'rnating (cloudflared: brew install cloudflared)."
done
[ -f "$BACK/.env" ] || fail "$BACK/.env yo'q. Nusxa oling: cp .env.example .env va TELEGRAM_BOT_TOKEN ni yozing."
[ -f "$BACK/config.yml" ] || cp "$BACK/config.yml.example" "$BACK/config.yml"
docker info >/dev/null 2>&1 || fail "Docker ishlamayapti. Docker Desktop'ni oching."

# Portlar band emasligini oldindan tekshiramiz
API_PORT=$(grep -E '^HTTP_PORT=' "$BACK/.env" | cut -d= -f2 | tr -d '[:space:]')
API_PORT=${API_PORT:-8090}
export API_PORT
for p in "$API_PORT" 5173; do
  if lsof -nP -iTCP:"$p" -sTCP:LISTEN >/dev/null 2>&1; then
    fail "$p-port band: $(lsof -nP -iTCP:"$p" -sTCP:LISTEN | awk 'NR==2{print $1" (PID "$2")"}'). Uni to'xtating yoki back-echo-master/.env da HTTP_PORT ni o'zgartiring."
  fi
done

# --- 1. Postgres ---------------------------------------------------------------
say "Postgres ishga tushirilmoqda..."
(cd "$BACK" && docker compose up -d postgres >/dev/null)
until (cd "$BACK" && docker compose exec -T postgres pg_isready -U postgres >/dev/null 2>&1); do sleep 1; done

has_tables=$(cd "$BACK" && docker compose exec -T postgres psql -U postgres -d safar -tAc "select to_regclass('public.listings') is not null" 2>/dev/null | tr -d '[:space:]' || true)
if [ "$has_tables" != "t" ]; then
  say "Jadvallar yaratilmoqda (birinchi marta)..."
  (cd "$BACK" && make db-init >/dev/null)
else
  # Keyinchalik qo'shilgan migratsiyalar: belgisi (ustun/jadval) yo'q bo'lsa, o'sha faylni qo'llaymiz
  psql_safar() { (cd "$BACK" && docker compose exec -T postgres psql -q -v ON_ERROR_STOP=1 -U postgres -d safar "$@"); }
  apply_if_missing() { # $1 = jadval, $2 = ustun, $3 = migratsiya fayli
    local n
    n=$(psql_safar -tAc "select count(*) from information_schema.columns where table_name='$1' and column_name='$2'" | tr -d '[:space:]')
    if [ "$n" = "0" ]; then
      say "Yangi migratsiya: $3"
      psql_safar < "$BACK/db/migrations/$3"
    fi
  }
  apply_if_missing_index() { # $1 = indeks nomi, $2 = migratsiya fayli
    local n
    n=$(psql_safar -tAc "select count(*) from pg_indexes where indexname='$1'" | tr -d '[:space:]')
    if [ "$n" = "0" ]; then
      say "Yangi migratsiya: $2"
      psql_safar < "$BACK/db/migrations/$2"
    fi
  }
  apply_if_missing listings amenities 202611040002_add_car_brand_amenities.sql
  apply_if_missing listings from_district 202611050001_add_listing_districts.sql
  apply_if_missing profiles blocked_at 202611050002_admin_block_settings.sql
  apply_if_missing listings parcel 202611060001_trip_features.sql
  apply_if_missing profiles gender 202611060002_profile_gender.sql
  apply_if_missing listings channel_message_id 202611080001_channel_search_misses.sql
  apply_if_missing listings followup_sent_at 202611080002_trip_feedback.sql
  apply_if_missing profiles verified 202611080003_verification_subscriptions.sql
  apply_if_missing notifications id 202611080004_notifications.sql
  apply_if_missing verification_files id 202611080005_verification_files.sql
  apply_if_missing verifications photos_count 202611080006_verification_privacy.sql
  apply_if_missing referrals invitee_id 202611130001_referrals.sql
  apply_if_missing recurring_trips id 202611130002_recurring_trips.sql
  apply_if_missing photos id 202611130003_photos.sql
  apply_if_missing ratings tags 202611130004_rating_tags.sql
  apply_if_missing driver_availability profile_id 202611130005_availability.sql
  apply_if_missing listing_shares id 202611140001_shares.sql
  apply_if_missing availability_log id 202611140002_availability_log.sql
  apply_if_missing subscriptions from_district 202611160001_subscription_districts.sql
  apply_if_missing support_messages id 202611180001_support_messages.sql
  apply_if_missing profiles licensed 202611220001_licensed.sql
  apply_if_missing_index listings_active_departs_idx 202612030001_indexes.sql
  apply_if_missing listing_views listing_id 202612200001_listing_views.sql
  apply_if_missing availability_outcomes outcome 202612210001_availability_outcomes.sql
  apply_if_missing tutorial_sent name 202612230001_tutorial_sent.sql
  # Qo'llab-quvvatlash kartasi (bor bo'lsa tegmaydi — admin paneldagi o'zgarishlar saqlanadi)
  psql_safar < "$BACK/db/migrations/202611050003_seed_support_card.sql"
fi

# Demo ma'lumotlar (faqat so'ralsa)
if [ "$SEED" = add ]; then
  say "Demo maʼlumotlar qöşilmoqda..."
  (cd "$BACK" && go run ./cmd/seed) || fail "Demo maʼlumot qöşilmadi"
elif [ "$SEED" = clear ]; then
  say "Demo maʼlumotlar öçirilmoqda..."
  (cd "$BACK" && go run ./cmd/seed -clear) || fail "Demo maʼlumot öçirilmadi"
fi

# --- 2. Mini App ---------------------------------------------------------------
# Yangi paket qo'shilganda (masalan, xarita uchun leaflet) avtomatik o'rnatiladi
if [ ! -d "$FRONT/node_modules/lucide-react" ] || [ ! -d "$FRONT/node_modules/leaflet" ]; then
  say "npm paketlari o'rnatilmoqda..."
  (cd "$FRONT" && npm install --no-audit --no-fund >/dev/null)
fi
if $HOT; then
  say "Mini App (vite dev) ishga tushirilmoqda..."
  (cd "$FRONT" && npm run dev -- --port 5173 --strictPort 2>&1 | prefix "[app]  " app) &
else
  say "Mini App yig'ilmoqda (build)..."
  (cd "$FRONT" && npx vite build --logLevel warn 2>&1 | prefix "[app]  " app) \
    || fail "Mini App build bo'lmadi. 'bad interpreter' bo'lsa: xattr -dr com.apple.quarantine \"$ROOT\""
  (cd "$FRONT" && npx vite preview --port 5173 --strictPort 2>&1 | prefix "[app]  " app) &
fi
for i in $(seq 1 60); do
  curl -s -o /dev/null http://localhost:5173/ && break
  [ "$i" = 60 ] && fail "Mini App 60 soniyada ochilmadi (yuqoridagi [app] xatoni qarang). 'bad interpreter' bo'lsa: xattr -dr com.apple.quarantine \"$ROOT\" yoki mini-app-shablon'da rm -rf node_modules && npm install"
  sleep 1
done

# --- 3. Tunnel -----------------------------------------------------------------
say "Cloudflare tunnel ochilmoqda..."
: > "$LOGS/tunnel.log"
cloudflared tunnel --no-autoupdate --url http://localhost:5173 >"$LOGS/tunnel.log" 2>&1 &
URL=""
for _ in $(seq 1 60); do
  URL=$(grep -Eo 'https://[a-z0-9-]+\.trycloudflare\.com' "$LOGS/tunnel.log" | head -1 || true)
  [ -n "$URL" ] && break
  sleep 1
done
[ -n "$URL" ] || fail "Tunnel manzili chiqmadi. Log: $LOGS/tunnel.log"

# .env dagi qiymatdan ustun turadi (godotenv mavjud o'zgaruvchilarni almashtirmaydi)
export TELEGRAM_WEB_APP_URL="$URL"
export HTTP_CORS_ORIGINS="http://localhost:5173,$URL"

# --- 4. API va bot ---------------------------------------------------------------
# Hujjat rasmlari uchun shifrlash kaliti: yo'q bo'lsa bir marta yaratib .env ga yozamiz
if ! grep -qE '^DOCS_ENCRYPTION_KEY=.{64}' "$BACK/.env"; then
  KEY=$(openssl rand -hex 32 2>/dev/null || head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')
  if grep -qE '^DOCS_ENCRYPTION_KEY=' "$BACK/.env"; then
    sed -i.bak "s/^DOCS_ENCRYPTION_KEY=.*/DOCS_ENCRYPTION_KEY=$KEY/" "$BACK/.env" && rm -f "$BACK/.env.bak"
  else
    printf '\nDOCS_ENCRYPTION_KEY=%s\n' "$KEY" >> "$BACK/.env"
  fi
  say "Hujjatlar uçun şifrlaş kaliti yaratildi (.env → DOCS_ENCRYPTION_KEY). Uni yöqotmang!"
fi
say "Backend yig'ilmoqda..."
(cd "$BACK" && mkdir -p bin && go build -o bin/api ./cmd/api && go build -o bin/bot ./cmd/bot)

say "API va bot ishga tushirilmoqda..."
(cd "$BACK" && ./bin/api 2>&1 | prefix "[api]  " api) &
(cd "$BACK" && ./bin/bot 2>&1 | prefix "[bot]  " bot) &

for i in $(seq 1 20); do
  curl -s -o /dev/null "http://localhost:$API_PORT/healthz" && break
  [ "$i" = 20 ] && fail "API ishga tushmadi (yuqoridagi [api] xatoni qarang)."
  sleep 1
done
# Yangi tunnel DNS'i bir necha soniyada tarqaladi — ochilmaguncha kutamiz (aks holda Telegram bo'sh oyna ko'rsatadi)
say "Tunnel tekshirilmoqda..."
ok=false
echo "url=$URL started=$(date -u +%FT%TZ)" > "$LOGS/status.log"
for _ in $(seq 1 45); do
  # sahifa ham, API ham tunnel orqali ochilishi kerak
  page=$(curl -s -o /dev/null -w '%{http_code} %{remote_ip}' --max-time 8 "$URL/" 2>&1 || true)
  code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 8 "$URL/v1/regions" || true)
  echo "$(date -u +%T) page=$page api=$code" >> "$LOGS/status.log"
  case "$page" in 200*) [ "$code" = "200" ] && { ok=true; break; } ;; esac
  sleep 2
done
if $ok; then
  echo "tunnel=ok" >> "$LOGS/status.log"
else
  echo "tunnel=fail" >> "$LOGS/status.log"
  printf '\033[1;31m✗ Tunnel 90 soniyada ochilmadi (%s).\033[0m\n' "$URL"
  printf '  Brauzerda shu manzilni oching. Ochilmasa — internet/provayder trycloudflare.com ni bloklayotgan bo'"'"'lishi mumkin: boshqa tarmoq yoki VPN bilan qayta urinib ko'"'"'ring.\n'
fi

ADMINS=$(grep -E '^ADMIN_TELEGRAM_IDS=' "$BACK/.env" | cut -d= -f2 | tr -d '[:space:]' || true)
printf '\n\033[1;30;102m  Safar tayyor  \033[0m\n'
printf '  Mini App:  %s\n' "$URL"
if $HOT; then printf '  Brauzerda: http://localhost:5173\n'; fi
printf '  Botingizga /start yozing — tugma shu manzilni ochadi.\n'
printf '  Eski xabarlardagi tugmalar eski tunnelni ochadi: yangi /start yoki pastdagi menyu tugmasidan foydalaning.\n'
if [ -z "$ADMINS" ]; then
  printf '  Admin panel: botga /myid yozing, raqamni back-echo-master/.env dagi ADMIN_TELEGRAM_IDS= ga qo'"'"'ying va qayta ishga tushiring.\n'
else
  printf '  Admin panel: Profil -> Admin panel (ID: %s)\n' "$ADMINS"
fi
printf '  To'"'"'xtatish: Ctrl+C\n\n'

wait
