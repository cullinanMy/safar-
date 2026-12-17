# Safar — shaharlararo safarlar (Telegram Mini App backend)

Haydovchi va yo'lovchilar bir-birini topadi: e'lon qo'yiladi, e'londa telefon ko'rinadi, odamlar to'g'ridan-to'g'ri qo'ng'iroq qiladi. Hozircha bron qilish, chat va bildirishnoma yo'q (Pro versiya uchun rejada).

## Auth

Mini App har so'rovga `Authorization: tma <initData>` yuboradi. `RequireTelegram` middleware (`internal/controller/http/telegram_auth.go`):

1. `initData`ni bot token bilan HMAC-SHA256 orqali tekshiradi (`internal/security/telegram_initdata.go`, Telegram spec bo'yicha; known-answer test bor).
2. `auth_date` eskirmaganini tekshiradi (`telegram.init_data_max_age_hours`, default 24).
3. Telegram user'ni `profiles` jadvaliga map qiladi (birinchi kirishda yaratadi, ism/username o'zgarsagina yozadi).

Local dev: `app.environment: local` **va** `telegram.dev_auth: true` bo'lsa `tma dev:<telegram_id>` imzosiz qabul qilinadi. Boshqa muhitda flag yoqilgan bo'lsa ham ishlamaydi (test bor).

JWT login/refresh (template'dagi) o'zgarmagan — admin panel uchun qoldirilgan.

## Endpointlar (`/v1`)

| Method | Path | Auth | Vazifa |
| --- | --- | --- | --- |
| GET | `/me` | tma | Profil (`onboarded` = rol + telefon bor) |
| PUT | `/me` | tma | `{role, phone, car_brand?, car_model?, amenities?}` — telefon `+998XXXXXXXXX`ga normallashadi; yo'lovchida mashina ma'lumotlari tozalanadi |
| GET | `/listings?kind=offer\|request&from=&to=&date=YYYY-MM-DD&amenities=a,b&page=&limit=` | tma | Faol e'lonlar, jo'nash vaqti bo'yicha; `amenities` — e'londa hammasi bo'lishi shart |
| GET | `/listings/{id}` | tma | E'lon + telefon |
| POST | `/listings` | tma | E'lon berish (201) |
| GET | `/me/listings` | tma | O'z e'lonlari (yopilganlari ham) |
| POST | `/listings/{id}/close` | tma | Faqat egasi yopadi |
| GET | `/regions` | public | Viloyat kodlari |
| GET | `/catalog` | public | Viloyat, qulaylik va marka kodlari |
| POST | `/feedback` | tma | Ilovaga baho `{rating 1..5, comment?, listing_id?}` (201) |
| GET | `/support` | public | Loyihani qo'llab-quvvatlash kartasi `{enabled, card_number, network, holder, bank, note}` |

Admin (`tma` + Telegram ID `ADMIN_TELEGRAM_IDS`da bo'lishi shart, aks holda 403 `admin_only`):

| Method | Path | Vazifa |
| --- | --- | --- |
| GET | `/admin/stats` | Foydalanuvchi/e'lon sonlari, bugungilar, top yo'nalishlar |
| GET | `/admin/users?role=&search=&page=&limit=` | Qidiruv: ism, `@username`, telefon, Telegram ID |
| POST | `/admin/users/{id}/block`, `/unblock` | Bloklangan: e'lon bera olmaydi (403 `blocked`), e'lonlari qidiruvda yashirin, xabar olmaydi. Adminni bloklab bo'lmaydi (409 `cannot_block_admin`) |
| GET | `/admin/listings?kind=&status=&search=` | Hamma e'lonlar (yopilganlari ham) |
| POST | `/admin/listings/{id}/close` | Istalgan e'lonni yopish |
| GET/PUT | `/admin/support` | Karta: 16 raqam (422 `invalid_card`), `enabled=false` — ilovada ko'rinmaydi |
| POST | `/admin/broadcast` `{audience: all\|driver\|passenger, text}` | Bot orqali ommaviy xabar (202, fonda ~25 xabar/s; 409 `broadcast_busy`, `bot_not_configured`) |
| GET | `/admin/broadcast` | Oxirgi ommaviy xabar holati |
| POST | `/admin/broadcast/media` (multipart: `file`, `audience`, `text`) | Rasm (10 MB), video yoki fayl (50 MB) bilan xabar: fayl bir marta yuklanadi, qolganlarga Telegram `file_id` bilan |
| GET | `/admin/feedback?rating=&page=` | Baholar va takliflar |

Admin bo'lish: botga `/myid` yozing → raqamni `.env`dagi `ADMIN_TELEGRAM_IDS=`ga qo'ying (bir nechta — vergul bilan) → API'ni qayta ishga tushiring. Mini App'da Profil → Admin panel.

OpenAPI: `/docs`, `/openapi.json`.

## Biznes qoidalar (`internal/usecase/listing`)

- `offer` — faqat `role=driver`; `request` — hamma.
- E'lon berish uchun profilda telefon bo'lishi shart; e'longa telefon nusxasi yoziladi.
- 14 viloyat kodi (`internal/entity/region.go`), aniq joy — erkin matn (≤80).
- Joylar 1–8, narx 0–10 000 000 so'm (0 = kelishiladi), izoh ≤500.
- Jo'nash vaqti: hozirdan (10 daqiqa chidam) 30 kungacha.
- Bir foydalanuvchida bir vaqtda ≤5 faol e'lon.

## Viloyat, tuman va shaharlar

- 14 hudud (`internal/entity/region.go`) va ularning 205 ta tumani hamda viloyatga bo'ysunuvchi shaharlari (`internal/entity/districts.json`, embed).
- Manba: `scripts/districts.raw.json` (2024–2026 viloyat statistika boshqarmalari, en.wikipedia bilan solishtirilgan). Yangilash: raw faylni tahrirlang va `python3 scripts/gen_districts.py` — backend JSON va frontend `src/shared/config/districts.ts` birga yangilanadi; o'zbekcha nomlar avtomatik yangi alifboga o'giriladi.
- E'londa `from_district` / `to_district` ixtiyoriy (`''` = butun viloyat); kod o'sha viloyatniki bo'lishi shart (422 `validation`).
- Viloyat ichidagi safar ham mumkin (Qarşi → Şahrisabz); faqat aynan bir joy (viloyat + tuman + aniq joy) bo'lmasin.
- Qidiruv `from_district` / `to_district` (`from`/`to` bilan birga): shu tuman **yoki** tumani ko'rsatilmagan e'lonlar.
- Bildirishnomalar hozircha viloyat darajasida moslaydi; xabarda tuman nomi ko'rinadi.
- Eslatma: Samarqand tumani ro'yxatda yo'q (2026-yil avgustda Samarqand shahri va Toyloq tumaniga qo'shilgani haqida xabar bor). Kerak bo'lsa raw faylga qaytarib qo'shing.

## Mashina va qulayliklar

- Haydovchi profilida `car_brand` (kodlar: `internal/entity/amenity.go` → `CarBrands`), `car_model` (erkin matn, model + rang) va `amenities`.
- Qulayliklar kodlari: `air_conditioner`, `big_trunk`, `petrol` (gaz emas), `charger`, `non_smoking`, `front_seat`, `parcels`, `pets`.
- `offer` e'lon: `amenities` yuborilmasa haydovchi profilidagilar olinadi (bo'sh massiv yuborilsa — bo'sh).
- `request` e'lon: yo'lovchiga kerakli qulayliklar.
- Qidiruv: `amenities=air_conditioner,petrol` — e'londa ikkalasi ham bo'lishi kerak (`@>`, GIN indeks).
- E'lon jo'nashdan 1 soat o'tgach qidiruvdan chiqadi; `date` filtri Toshkent vaqti (UTC+5).

## Xato kodlari

Huma problem+json, `detail` — barqaror kod (frontend tarjima qiladi):

| Status | detail |
| --- | --- |
| 401 | (matn) — initData yo'q yoki noto'g'ri |
| 403 | `driver_only`, `forbidden`, `blocked`, `admin_only` |
| 404 | `not_found` |
| 409 | `phone_required`, `too_many_listings`, `already_closed`, `cannot_block_admin`, `broadcast_busy`, `bot_not_configured` |
| 422 | `validation` (+ `errors[].location`, masalan `body.seats`), `invalid_phone`, `invalid_role`, `invalid_card` |

## Bildirishnomalar (mos kelish)

Yangi e'lon yaratilganda (`listing.Service` → `CreatedHook`) `internal/usecase/matching` fon rejimida moslarni topadi va bot orqali xabar yuboradi:

| Yangi e'lon | Kimga boradi | Shartlar |
| --- | --- | --- |
| Haydovchi taklifi (`offer`) | Mos yo'lovchilarga | bir xil yo'nalish (viloyat → viloyat); jo'nash ±3 soat; yo'lovchi soni ≤ bo'sh joy; yo'lovchiga kerakli qulayliklar mashinada bor |
| Yo'lovchi buyurtmasi (`request`) | Mos haydovchilarga | bir xil yo'nalish; ±3 soat; bo'sh joy ≥ yo'lovchi soni; mashinada kerakli qulayliklarning hammasi bor |

- Faqat faol, eskirmagan e'lonlar; o'z e'loniga xabar bormaydi; bir odamga bitta xabar; bitta e'londan ko'pi bilan 30 kishiga.
- Xabarda: yo'nalish, vaqt, joy/narx, mashina, qulayliklar, ism va telefon + "Eʼlonni körish" tugmasi (Mini App'da `/listings/{id}`).
- E'lon muallifi ham bitta xulosa oladi: "sizga mos N ta haydovçi/yölovçi bor" + birinchi 3 tasining vaqti va telefoni; tugma qidiruvni shu yo'nalish bilan ochadi (`/search?kind=&from=&to=`).
- Til — foydalanuvchining Telegram tili (`ru*` → ruscha, qolgani o'zbekcha, yangi alifbo).
- Foydalanuvchi botni hech ochmagan yoki bloklagan bo'lsa Telegram xato qaytaradi — o'tkazib yuboriladi, boshqalarga ketaveradi.
- Yoqish: `telegram.notifications: true` (default) + `TELEGRAM_BOT_TOKEN` + `TELEGRAM_WEB_APP_URL`. Biri yo'q bo'lsa o'chiq va logda yoziladi.
- Test uchun `TELEGRAM_API_BASE_URL` bilan soxta Bot API serverga yo'naltirish mumkin.
- SQL: `FindMatchingListings` (`@>` / `<@` qulayliklar, GIN indeks).

## Bot

O'zbekcha matnlar 2026-yilgi yangi lotin alifbosida: `ö`, `ğ`, `ş`, `ç`, tutuq belgisi `ʼ`.


`cmd/bot` — long polling. `/myid` — foydalanuvchining Telegram ID'si (admin qilish uchun). `/start`da Mini App tugmasi (uz/ru), chat menyu tugmasini Mini App'ga o'rnatadi. Logika `internal/usecase/bot`da, HTTP klient `internal/platform/telegram`da. Pro versiyadagi bildirishnomalar shu klient orqali qo'shiladi.

```bash
TELEGRAM_BOT_TOKEN=... TELEGRAM_WEB_APP_URL=https://... make run-bot
```

## Ishga tushirish (local)

Eng osoni — loyiha ildizida `./dev.sh` (Postgres, build qilingan Mini App, tunnel, API, bot; yangi migratsiyalarni o'zi qo'llaydi). `./dev.sh --hot` — vite dev server.

Qo'lda:

```bash
cp config.yml.example config.yml        # telegram.dev_auth: true, environment: local
docker compose up -d postgres
DATABASE_DSN=postgres://postgres:postgres@localhost:5432/safar?sslmode=disable make migrate-apply
DATABASE_DSN=... AUTH_SIGNING_KEY=dev make run   # :8080
```

Production: `TELEGRAM_BOT_TOKEN` majburiy (bo'lmasa API ishga tushmaydi), `HTTP_CORS_ORIGINS`ga Mini App domeni.

## Eslatma: generatsiya qilingan fayllar

Bu o'zgarishlar sqlc/atlas o'rnatilmagan muhitda yozilgan: `internal/repo/sqlc/*` qo'lda sqlc formatida, migratsiya Atlas formatida, `atlas.sum` Atlas algoritmi bilan hisoblangan. Real Postgres 16'da migratsiya va barcha so'rovlar sinalgan. Birinchi imkonda `make sqlc` va `make migrate-lint` ishga tushiring — natija ekvivalent bo'lishi kerak.


## Safar funksiyalari (2026-11-06)

- **Mashina katalogi**: `entity.CarMakes` — marka → modellar (`chevrolet_cobalt`, `byd_song_plus`...). Haydovchi profilida `car_brand` = model yoki marka kodi; `car_model` endi rang/izoh.
  Yo'lovchi buyurtmada `car_brands` (mos mashinalar) tanlaydi: marka kodi = istalgan modeli. Qidiruv: `GET /listings?kind=offer&cars=byd,chevrolet_cobalt`. Bildirishnomalar ham shu bo'yicha filtrlanadi.
- **Pochta**: buyurtmada `parcel: true` — o'rindiq 1, `parcels` qulayligi avtomatik kerak bo'ladi (pochta oladigan haydovchilarga xabar). Qidiruv: `kind=request&parcel=true|false`.
- **Olib ketish nuqtasi**: faqat buyurtmada `pickup_lat/pickup_lng` (O'zbekiston chegarasida). Listing DTO: `pickup: {lat, lng} | null`. Bot xabarida Yandex xarita havolasi.
- **"Topdim"**: `POST /listings/{id}/close` `{reason: found_safar|found_other|cancelled}` (body ixtiyoriy = cancelled). Admin statistikasida `found_via_safar`.
- **Ism tahrirlash**: `PUT /me` `{name}` → `profiles.name_locked = true`, Telegram'dagi ism endi ustidan yozmaydi. Telefon o'zgarsa faol e'lonlarda ham yangilanadi.
- **Bloklash sababi**: `POST /admin/users/{id}/block` `{reason}` — `blocked_reason` foydalanuvchiga ko'rinadi, bot xabar yuboradi (blokdan chiqarilganda ham).
- **Demo ma'lumotlar**: `go run ./cmd/seed` (yoki `./dev.sh --seed`) — Telegram ID 990000001.. bo'lgan 26 ta demo foydalanuvchi, ~55 e'lon, baholar. `-clear` — o'chirish. Bot xabar yubormaydi.
- sqlc endi ishlaydi: `sqlc generate` (v1.27). So'rovlarda `sqlc.embed(l)` va `RETURNING *` ishlatiladi.

## Kanal, talab, olib ketish manzili (2026-11-08)

- **Kanalga avtomatik e'lon**: `TELEGRAM_CHANNEL_ID=@kanal` (bot kanalda admin). Har yangi e'lon kanalga tushadi (telefon raqamsiz, "Eʼlonni oçiş" tugmasi → `t.me/<bot>?start=l_<id>` → bot Mini App tugmasini beradi). Yopilganda post "✅ YOPILDI" deb tahrirlanadi (`listings.channel_message_id`). Kod: `usecase/channel`, matn: `matching.ChannelText`.
- **Topilmagan qidiruvlar**: aniq yo'nalishli bo'sh qidiruv `search_misses` ga yoziladi; `GET /admin/search-misses?days=7` — yo'nalish bo'yicha jamlanma (admin panel "Topilmadi").
- **Olib ketish manzili**: `pickup_address` (160 belgi) — front GPS'dan Nominatim orqali manzilni oladi + mo'ljal; haydovchi "Yo'l ko'rsatish (Yandex)" tugmasini ko'radi.

## Safardan keyin: "Bo'ldimi?", reyting, shikoyat (2026-11-08, 2-bosqich)

Migratsiya `202611080002_trip_feedback.sql`: `listings.followup_sent_at`, `contacts`, `ratings`, `reports`.

- **Bog'lanish qaydi**: Mini App'da "Qo'ng'iroq / Nusxalash / Yozish" bosilganda `POST /listings/{id}/contact` (jim, xato bo'lsa e'tibor berilmaydi). `contacts(listing_id, viewer_id)` — keyin "kim bilan ketdingiz?" ro'yxati shundan.
- **Bot follow-up** (`usecase/trip`, `cmd/api` ichida 5 daqiqalik ticker): jo'nash vaqtidan 90 daqiqa o'tgach faol e'lon egasiga bot "Bo'ldimi?" so'raydi (inline: Safar orqali topdim / Boshqa joydan / Bo'lmadi). Javob `callback_query` → `cmd/bot` → `trip.HandleCallback` (`fu:`/`rt:`/`st:` prefikslar) → e'lon yopiladi, kerak bo'lsa hamkasbni tanlab 1–5 yulduz. 36 soatdan keyin javob bo'lmasa e'lon `close_reason='expired'` bilan avtomatik yopiladi (3 kundan eski e'lonlarga follow-up yuborilmaydi).
- **Reyting**: `POST /ratings {to_profile_id, listing_id, stars, comment?}` — faqat shu e'lon bo'yicha bog'langan taraflar; bitta e'longa bir marta (`unique(from, listing)`); o'zini baholab bo'lmaydi (`self_rating`). `GET /listings/{id}/counterparts` — egasi uchun bog'langanlar ro'yxati. E'lon egasida `owner.rating` (o'rtacha), `owner.rating_count` — kartada "★ 4.8 (12)". Mini App: "Topdim → Safar orqali topdim" → `RateUserSheet` (kim bilan?) → `RateAppSheet`.
- **Shikoyat**: `POST /reports {listing_id | target_id, reason: fake|wrong_phone|rude|no_show|other, comment?}`; kuniga 10 ta (`too_many_reports`). Admin: `GET /admin/reports?status=open|resolved`, `POST /admin/reports/{id}/resolve`; statistikada `reports_open`. Mini App: e'lon sahifasida "Şikoyat qiliş" (egasi uchun ko'rinmaydi), admin panelda "Şikoyatlar" tab (yopish / sabab bilan bloklash — bloklash shikoyatni ham yopadi).

## Tasdiqlangan haydovchi, obuna, qayta joylash (2026-11-08, 3-bosqich)

Migratsiya `202611080003_verification_subscriptions.sql`: `profiles.verified/verified_at`, `verifications`, `subscriptions`.

- **Tasdiqlash** (`usecase/verification`): Mini App profilida haydovchi "Hujjat yuborish (bot)" → `t.me/<bot>?start=verify` → bot rasm so'raydi (guvohnoma, texpasport, mashina; kamida 2, ko'pi 6) → "✅ Yuborish" (`vf:submit`) → `ADMIN_TELEGRAM_IDS` dagi adminlarga bot xabar + Mini App tugmasi (`/admin?tab=verify`). Rasmlar Telegram'da qoladi, bizda faqat `file_id`; admin panel ularni `GET /admin/verifications/{id}/photos/{n}` proxy orqali ko'radi (bot `getFile`). `POST /admin/verifications/{id}/approve|reject {reason}` → `profiles.verified`, haydovchiga bot xabar. `POST /admin/users/{id}/unverify` — belgini olib tashlash. `GET /me/verification` — holat (`status: ''|draft|pending|approved|rejected`, `bot_link`). E'lonlarda `owner.verified` → ✅ "Tasdiqlangan"; qidiruvda `verified=true` filtri. Bot uchun `TELEGRAM_BOT_USERNAME` berilmasa `getMe` dan olinadi.
- **Obuna** (`usecase/subscription`): `GET/POST /subscriptions`, `DELETE /subscriptions/{id}`; bitta odamga 5 ta. Yangi e'lon yaratilganda (`listing.CreatedHook`) shu `kind+from+to` obunachilarga bot xabar + "E'lonni ochish" (matn: `matching.SubscriptionMessage`). Mini App: qidiruvda yo'nalish tanlangach "🔔 Xabar berish" tugmasi, profilda "Obunalar" ro'yxati.
- **Qayta joylash**: faqat frontend — yopilgan e'londa "Qayta joylash" → `/new` sahifasi `location.state.repeat` dan to'ldiriladi (yo'nalish, joy, narx, qulayliklar, izoh, mashina, pochta, nuqta); sana/vaqt qayta tanlanadi.

## Ilova ichidagi qo'ng'iroqcha (2026-11-08)

Migratsiya `202611080004_notifications.sql` (`notifications`). `usecase/notification` — `Notifier.Push(profileID, kind, text, url)`: bot xabarining nusxasi (birinchi qator — sarlavha). Kimlar yozadi: `matching` (mos e'lon), `subscription` (obuna), `trip` (kimdir telefonni oldi — `contact`, "Bo'ldimi?" — `followup`, baho — `rating`), `verification` (natija), `admin` (broadcast, bloklash). Bot bo'lmasa ham ishlaydi (obuna/kontakt/baho). API: `GET /notifications` (items + unread), `GET /notifications/unread`, `POST /notifications/{id}/read`, `POST /notifications/read-all`. 60 kundan eskilar trip ticker'ida o'chiriladi. Mini App: bosh sahifada 🔔 + son (45 soniyada yangilanadi), `/notifications` sahifasi — bosilsa o'qilgan bo'ladi va `url` ochiladi.

### Hujjatlarni Web App ichida yuklash (2026-11-08)

Migratsiya `202611080005_verification_files.sql` (`verification_files`, bytea). Asosiy yo'l endi Mini App: profil kartasida "Rasm qo'shish" (kamera/galereya, bir nechtasini birdan) → brauzerda 1600px/JPEG 0.82 ga siqiladi (`profile/model/image.ts`) → `POST /me/verification/photos` (multipart `file`, jpg/png/webp, ≤6 MB) → `verifications.file_ids` ga `db:<uuid>` yoziladi. `DELETE /me/verification/photos/{n}`, `GET /me/verification/photos/{n}` (o'z rasmi), `POST /me/verification/submit` (≥2 rasm) → adminlarga bot xabari + bildirishnoma. Admin rasmlari `GET /admin/verifications/{id}/photos/{n}` — `db:` bo'lsa bazadan, aks holda Telegram'dan. Bot orqali yuborish zaxira sifatida ishlaydi. Xato kodlari: `bad_image`, `file_too_big`, `too_few_photos`, `too_many_photos`, `verification_pending`, `already_verified`, `no_draft`.

### Hujjatlar xavfsizligi (2026-11-08 audit)

Kim ko'radi: haydovchi faqat o'zinikini (`/me/verification/photos/{n}`, `Latest(profile)` bo'yicha), adminlar (`ADMIN_TELEGRAM_IDS`) `/admin/...` orqali — ikkala yo'l ham Telegram initData imzosi (24 soat) ortida. Admin ro'yxatiga faqat ishonchli odamlarni qo'shing: ular barcha hujjatlarni ko'radi.
- **Shifrlash**: Web App'dan kelgan rasmlar bazaga AES-256-GCM bilan yoziladi (`verification_files.encrypted`), kalit — `DOCS_ENCRYPTION_KEY` (64 hex, `openssl rand -hex 32`; `dev.sh` yo'q bo'lsa o'zi yaratadi). `local` dan boshqa muhitda kalit bo'lmasa API ishga tushmaydi. Kalit yo'qolsa eski rasmlar ochilmaydi (`ErrNoKey`) — zaxira nusxasini alohida saqlang.
- **Saqlash muddati**: tasdiqlash/rad etish bilan rasm baytlari o'chiriladi (`PurgeVerificationFiles`), Telegram `file_id` lar ham tozalanadi, faqat `photos_count` qoladi. 14 kun yuborilmagan qoralamalar 5 daqiqalik ticker'da o'chiriladi. Profil o'chsa CASCADE.
- **Kirish tekshiruvi**: fayl turi mijoz aytganiga emas, magic bytes'ga qarab aniqlanadi (JPEG/PNG/WebP), 6 MB chegara, bloklangan foydalanuvchi yuklay olmaydi, bir so'rovda 6 ta rasm.
- **Kesh/loglar**: rasm javoblari `Cache-Control: no-store`; request logida faqat yo'l shabloni (`/admin/verifications/{id}/photos/{n}`), URL/body yo'q. Frontend rasmni canvas orqali qayta kodlaydi — EXIF (GPS) o'chadi.
- **Bot yo'li** (zaxira): rasm Telegram'da qoladi, faqat bot tokeni bilan olinadi — token sir, oqib chiqsa BotFather'da `/revoke`.
- Qolgan ish (serverda): Postgres zaxira nusxalari ham shifrlangan diskda bo'lsin; HTTPS (Let's Encrypt).

## Production (2026-11-10)

`deploy/` — bitta VPS uchun Docker Compose: Caddy (HTTPS + Mini App static + `/v1` proxy), api, bot, postgres, `migrate` (o'z runner: `schema_migrations`, har fayl bitta tranzaksiyada). `deploy/README.md` — qadamlar. Mac'dan `deploy/deploy.sh root@IP` (rsync + update), serverda `setup.sh` (birinchi marta) — sirlarni (`POSTGRES_PASSWORD`, `AUTH_SIGNING_KEY`, `DOCS_ENCRYPTION_KEY`) o'zi yaratadi. `APP_ENV=production` bo'lgani uchun `TELEGRAM_DEV_AUTH` ishlamaydi va `DOCS_ENCRYPTION_KEY` majburiy. Rate limit: 300 so'rov/daqiqa/IP (`X-Forwarded-For` Caddy'dan).


## 2026-11-13: ulashish, kunlik hisobot, taklif, doimiy reys, rasmlar, belgili baholar

- **Ulashish**: e'lon sahifasida "Ulashish" / "Guruhlarga ulashish" — `t.me/share/url` + havola `t.me/<bot>?start=l_<id>` (bot "E'lonni ochish" tugmasini beradi). Yangi e'londan keyin banner taklif qiladi. Backend o'zgarmadi (bot matni umumiy: "Safardagi eʼlon").
- **Kunlik hisobot** (`usecase/admin/daily.go`): har kuni 08:00 (Toshkent) dan keyingi birinchi tickda `ADMIN_TELEGRAM_IDS` ga kechagi kun: yangi foydalanuvchi/e'lon, qo'ng'iroqlar, topildi, baholar, natijasiz qidiruvlar (top-3), "Kelmadi" ≥2 marta (30 kun), kutayotgan hujjat/shikoyat. Holat `app_settings.daily_report_last` (JSON) — qayta ishga tushsa ikki marta ketmaydi.
- **Do'stni taklif qilish** (`usecase/referral`): `referral_codes` (har profilga 8 belgili kod), `referrals` (invitee → inviter). Havola `t.me/<bot>?start=r_<kod>` → bot Mini App'ni `?ref=<kod>` bilan ochadi → `useClaimReferral` `POST /me/referral/claim`. Faqat 48 soat ichida qo'shilgan yangi odam, o'zini emas, bir marta. `GET /me/referral`, admin `GET /admin/referrals`. Taklif qilganga qo'ng'iroqcha (`referral`).
- **Doimiy reys** (`usecase/recurring`, jadval `recurring_trips`): shablon = e'lon maydonlari + `depart_time` (HH:MM) + `weekdays` (Du=1 … Ya=64). API har daqiqada: 19:00 dan keyin ertangi kun uchun bot "Ertaga yurasizmi?" (`rt:<id>:y|n`) so'raydi; bot jarayoni faqat javobni yozadi (`confirmed_for`), e'lonni API `listing.Service.Create` bilan joylaydi (matching/obuna/kanal hooklari ishlaydi). `MarkAsked`/`MarkPosted` shartli — ikki marta so'ralmaydi/joylanmaydi. Ko'pi bilan 3 ta. `GET/POST /recurring`, `POST /recurring/{id}/active`, `DELETE /recurring/{id}`. Frontend: e'lon formasida "Bir marta / Doimiy reys" + hafta kunlari, "E'lonlarim" tepasida ro'yxat (to'xtatish/o'chirish).
- **Rasmlar** (`usecase/photo`, jadval `photos`, `profiles.avatar_id`): profil rasmi (hamma) va mashina rasmlari (haydovchi, 3 tagacha). Server har rasmni qayta kodlaydi (JPEG, 1600px, EXIF/GPS yo'q, 40 Mpx dan katta rad). Fayllar `MEDIA_STORAGE=disk` (default) — `MEDIA_DIR` (Docker volume `media`), yoki `MEDIA_STORAGE=minio` (integrations.minio). `GET /v1/media/<id>.jpg` ochiq, `immutable` kesh. `POST /me/photos/{avatar|car}`, `GET /me/photos`, `DELETE /me/photos/{id}`, admin `POST /admin/users/{id}/photos/purge`. **Diqqat:** rasmlar kunlik DB zaxirasiga kirmaydi.
- **Belgili baholar va haydovchi sahifasi**: `ratings.tags` — erkin matn o'rniga tayyor belgilar (`entity/rating_tags.go`): 4–5 yulduz maqtov, 1–3 e'tiroz, baholanayotganning shu safardagi roliga mos. `GET /profiles/{id}` — ochiq sahifa (telefonsiz): rasm, mashina va rasmlari, reyting, "Safar orqali" safarlar, belgilar sanog'i. Frontend `/u/:id`, e'londagi odam kartasi shu yerga olib boradi. Admin: `GET /admin/no-shows` ("Kelmadi" ≥2 marta / 30 kun).
- Smoke: eski 53 + yangi 31 tekshiruv o'tdi.

- **"Hozir boʻşman"** (`usecase/availability`, jadval `driver_availability`): yoʻnalishsiz boʻsh haydovchi hudud + joylar + muddat (1–24 soat) belgilaydi. Yoʻlovchi qidiruvida (`GET /available-drivers?region=`) shu viloyatdagi boʻsh haydovchilar **telefoni bilan** chiqadi (e'lon topilmaganda ham). Shu viloyatdan yangi buyurtma chiqsa `ListingCreated` hook orqali bot va qoʻngʻiroqcha xabar beradi. Muddati oʻtganlar tickda tozalanadi. `GET/POST/DELETE /me/availability`. Frontend: haydovchi bosh sahifasida `<FreeNowCard />`, yoʻlovchi qidiruvida `<FreeDrivers />`.
- Yoʻlovchi oʻz buyurtmasida "Yoʻl koʻrsatish" tugmalarini koʻrmaydi (nuqtani oʻzi belgilagan), faqat "Xaritada koʻrish".
- **Ulashish statistikasi**: `POST /listings/{id}/share` (tugma bosilganda), jadval `listing_shares`; admin `GET /admin/shares` (jami, hafta, ulashgan odamlar, top e'lonlar) va kunlik hisobotda "Eʼlon ulaşildi".
- **"Hozir boʻşman" statistikasi**: har bosish `availability_log` ga yoziladi; admin `GET /admin/free-drivers` (hozir boʻsh, hafta bosishlar/haydovchilar, jami, viloyatlar boʻyicha); kunlik hisobotda ham.
- Ulashish havolasi matnning oxirida (Telegram `url` parametri boʻsh, havola `text` ichida).
- Qidiruvdagi "Soat" chiplari ikki qatorga oʻraladi; gorizontal chip qatorlarida oʻng chekka soʻnadi (davomi borligi koʻrinsin).
- **Admin → Kun**: `GET /admin/listings?day=YYYY-MM-DD` (Toshkent kuni, o'tgan kunlar ham, yopilganlar bilan); frontend `DayTab` — ← kun → va kalendar.
- Yangi foydalanuvchi darhol `passenger` roli bilan yaratiladi (`UpsertProfileIdentity`); onboarding faqat telefonni so'raydi, haydovchi profilda rolni almashtiradi. Roli bo'sh eski akkauntlarga bosh sahifada "Kim bölib kirasiz? · Tanlaş" chiqadi.
- Profil: rol kartasi eng tepada (`#role`), bosh sahifadagi "Almaştiriş" → `/profile#role`; yo'lovchiga o'tish darhol saqlanadi, haydovchiga o'tish mashina maydonlariga suradi. Yo'riqnoma oxirida `SupportBlock` (katta raqam, Telegram + qo'ng'iroq). Obunada ixtiyoriy tumanlar (`subscriptions.from_district/to_district`, xabar viloyat bo'yicha).
- **Bot relay** (`usecase/relay`): botga yozilgan oddiy matn adminlarga (`ADMIN_TELEGRAM_IDS`) `#u<telegram_id>` tegi bilan boradi; admin shu xabarga Telegram'da reply qilsa, javob foydalanuvchiga bot nomidan ketadi. Bir odamdan daqiqasiga 1 xabar, bloklanganlar jim. Buyruqlar va hujjat rasmlari oldingidek.
- **Admin panel «Xabarlar»** (`usecase/inbox`, jadval `support_messages`): relay har ikki yoʻnalishdagi xabarni saqlaydi (`WithStore`). API: `GET /admin/users?blocked=true` — faqat bloklanganlar. `GET /admin/inbox` (suhbatlar: oxirgi xabar, `unread`, profil), `GET /admin/inbox/{telegram_id}` (suhbat, ochilganda oʻqilgan), `POST /admin/inbox/{telegram_id}/reply` (`text` → bot orqali «💬 Safar admini javobi», `not_delivered` = bot bloklangan). Telegram'dagi reply ham, paneldagi javob ham bitta suhbatda koʻrinadi.
- **Taksi litsenziyasi** (`profiles.licensed`): haydovchi hujjatlar qatorida litsenziyani ham yuboradi (bot koʻrsatmasida 4-band); tasdiqlash yagona — `POST /admin/verifications/{id}/approve` `verified` va `licensed` ni birga yoqadi (revoke ikkalasini oʻchiradi). API javoblarida `licensed` qoladi, UI alohida belgi chiqarmaydi.
- **Admin foydalanuvchi sahifasi**: `GET /admin/users/{id}` → `user` (adminUserDTO), `stats` (eʼlonlar, qoʻngʻiroqlar, reyting, no-show, shikoyatlar, taklif, ulashish, botga xabarlar), `inviter`, `ratings` (kim, yulduz, teglar, yoʻnalish), `listings`, `reports` — har biri 50 tagacha (`admin.UserDetailLimit`).
- **Indekslar** (`202612030001_indexes.sql`): faol eʼlonlar (`kind, departs_at` / `kind, to_region, departs_at` WHERE active), notifications (profile, created), reports (target / reporter), ratings (to, created), profiles(created), driver_availability(until). Yangi soʻrov qoʻshganda `EXPLAIN` bilan tekshiring; `listings_search_idx` faqat `from_region` berilganda toʻliq ishlaydi.
