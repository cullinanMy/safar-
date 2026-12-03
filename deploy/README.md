# Safar — serverga chiqarish

Bitta VPS (Ubuntu 22.04/24.04, 1–2 GB RAM yetadi) + domen. Hammasi Docker'da:

| Xizmat | Nima | Port |
|---|---|---|
| `web` | Caddy: HTTPS (Let's Encrypt avtomatik) + Mini App statik fayllari, `/v1` → api | 80, 443 |
| `api` | Go API (`cmd/api`), ticker'lar (follow-up, tozalash) | ichki 8080 |
| `bot` | Telegram bot (long polling) | — |
| `postgres` | Postgres 16, `postgres-data` volume | ichki |
| `migrate` | bir martalik: `db/migrations/*.sql` tartib bilan (`schema_migrations`) | — |

## 1. DNS
Domen panelida **A yozuv**: `@` (yoki `safar`) → server IP. Tarqalishini tekshirish: `dig +short DOMEN`.

## 2. Serverga kirish va kod
Mac'da (loyiha papkasida):
```bash
./deploy/deploy.sh root@SERVER_IP
```
Bu kodni `/opt/safar` ga ko'chiradi (`.env` lar ko'chmaydi).

## 3. Birinchi sozlash (serverda)
```bash
ssh root@SERVER_IP
bash /opt/safar/deploy/setup.sh      # Docker o'rnatadi, deploy/.env yaratadi, sirlarni generatsiya qiladi
nano /opt/safar/deploy/.env          # DOMAIN, TELEGRAM_BOT_TOKEN, TELEGRAM_BOT_USERNAME, ADMIN_TELEGRAM_IDS
bash /opt/safar/deploy/setup.sh      # yig'adi va ishga tushiradi (3–5 daqiqa)
```
Firewall bo'lsa: `ufw allow 22,80,443/tcp && ufw allow 443/udp`.

Tekshiruv: `https://DOMEN/healthz` → `ok`; `https://DOMEN` → Mini App.

## 4. BotFather
- `/setmenubutton` → bot → `https://DOMEN` (tugma nomi: Safar)
- `/newapp` (yoki `/myapps` → tahrirlash) → Web App URL: `https://DOMEN`
- Eski tunnel manzili (`*.trycloudflare.com`) endi kerak emas.

## Himoya va holat (bir marta, keyin istalgan vaqt)
```bash
ssh root@SERVER_IP 'bash /opt/safar/deploy/harden.sh'
```
ufw (22/80/443), fail2ban, avtomatik xavfsizlik yangilanishlari, SSH faqat kalit bilan (kalit bo'lsa), backup cron, holat hisoboti.
Oldin Mac'dan kalit yuboring: `ssh-copy-id root@SERVER_IP`.

Rate limit: foydalanuvchi (Telegram ID) bo'yicha 300 so'rov/daqiqa, IP bo'yicha 20 barobar ko'p — mobil operatorlar (CGNAT) minglab abonentni bitta IP ostiga chiqaradi, ular bir-birini bloklamasin.

Monitoring: UptimeRobot (bepul) → HTTPS monitor `https://DOMEN/healthz`, 5 daqiqa, Telegram alert. Server yiqilsa 5 daqiqada xabar keladi.

## GitHub'dan avtomatik deploy (CI/CD)
`main` ga push → GitHub Actions: Go testlar + Mini App build → yashil bo'lsa serverga rsync + `update.sh` → `/healthz` tekshiruvi.
Workflow: `.github/workflows/deploy.yml`. Bir marta sozlash:

1. Mac'da faqat deploy uchun alohida kalit (parolsiz):
   ```bash
   ssh-keygen -t ed25519 -N "" -C safar-deploy -f ~/.ssh/safar_deploy
   ssh root@SERVER_IP "mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys" < ~/.ssh/safar_deploy.pub
   ```
2. GitHub → repo → **Settings → Secrets and variables → Actions → New repository secret**:
   - `DEPLOY_HOST` = server IP
   - `DEPLOY_KEY` = `cat ~/.ssh/safar_deploy` natijasi (butunlay, `-----BEGIN` dan `-----END` gacha)
3. `git push` — Actions bo'limida jarayonni ko'rasiz (3–5 daqiqa). Qo'lda: Actions → Deploy → Run workflow.

Kalit oqib chiqsa: serverda `authorized_keys` dan `safar-deploy` qatorini o'chirib, yangisini yarating. `deploy.sh` zaxira yo'l sifatida qoladi.

## Yangilash (qo'lda)
Mac'da: `./deploy/deploy.sh root@SERVER_IP` — kodni ko'chiradi, qayta yig'adi, yangi migratsiyalarni qo'llaydi, qayta ishga tushiradi (bir necha soniya uzilish).

## Kundalik
```bash
cd /opt/safar/deploy
docker compose ps                 # holat
docker compose logs -f api bot    # loglar
docker compose restart bot        # faqat botni qayta
bash backup.sh                    # baza nusxasi → Telegram (serverda qolmaydi)
```
Kunlik backup (har kecha 03:00, bot birinchi adminga fayl yuboradi; boshqa chat uchun `.env` → `BACKUP_CHAT_ID`):
```bash
(crontab -l 2>/dev/null; echo "0 3 * * * /opt/safar/deploy/backup.sh >> /var/log/safar-backup.log 2>&1") | crontab -
```
Tiklash: faylni serverga yuklab, `gunzip -c safar-....sql.gz | docker compose exec -T postgres psql -U safar -d safar` (bo'sh bazaga).

## Sirlar
`deploy/.env` (chmod 600) — serverda qoladi, git'ga tushmaydi. `DOCS_ENCRYPTION_KEY` yo'qolsa haydovchi hujjatlari ochilmaydi: `.env` nusxasini xavfsiz joyda saqlang (parol menejeri). Bot tokeni oqib chiqsa — BotFather `/revoke`, `.env` ni yangilab `docker compose up -d`.

## Mac'dagi dev
`./dev.sh` avvalgidek ishlaydi (alohida baza, tunnel). Production'ga faqat `deploy/deploy.sh` orqali chiqariladi.
