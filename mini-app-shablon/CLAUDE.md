---
name: mini-app-shablon
description: Telegram Mini App shabloni — arxitektura, papka strukturasi, qoidalar va yangi feature qo'shish tartibi (AI va dasturchi uchun)
yangilangan: 2026-11-02
ega: saidxon
holat: tekshirilgan
---

# Safar Mini App (Telegram Mini App shablonidan)

## Loyiha: Safar

Shaharlararo safarlar: haydovchi bo'sh joy e'lon qiladi (`offer`), yo'lovchi so'rov qoldiradi (`request`), e'londa telefon ko'rinadi — odamlar qo'ng'iroq qilib kelishadi. Backend: `back-echo-master` (`docs/safar.md`).

| Feature | Sahifalar | Izoh |
| --- | --- | --- |
| `home` | `/` | menyu kartalari (rolga qarab matn o'zgaradi), pastki tab yo'q |
| `listings` | `/search`, `/listings/:id`, `/new`, `/my` | qidiruv filtri (yo'nalish, sana, qulayliklar) — zustand `app-listings-search`, ro'yxat — `useInfiniteQuery` |
| `profile` | `/profile`, `/onboarding?next=` | rol, telefon, til/mavzu; haydovchi: marka, model, qulayliklar; `<VerificationCard />` — tasdiqlash holati, hujjat botga (`bot_link`) |
| `settings` | `/settings` | eski sahifa, endi sozlamalar profil ichida |
| `admin` | `/admin?tab=stats\|inbox\|day\|demand\|verify\|reports\|users\|listings\|feedback\|broadcast\|support` | faqat `me.is_admin` (backend `ADMIN_TELEGRAM_IDS`); kirish — Profil'dagi sariq "Admin panel" tugmasi |
| `feedback` | (sahifa yo'q) | `<RateAppSheet />` — 1–5 yulduz + taklif (`POST /v1/feedback`); Profil va "Topdim"dan keyin |
| `home` → `/help` | `/help` | Yo'riqnoma: yo'lovchi/haydovchi qadamlari + FAQ |
| `notifications` | `/notifications` | 🔔 `<NotificationBell />` bosh sahifa sarlavhasida (o'qilmaganlar soni, 45 s polling), ro'yxat sahifasi; bosilsa o'qilgan + `url` ochiladi |
| `subscriptions` | (sahifa yo'q) | `<RouteBell />` qidiruvda (yo'nalishga obuna, 5 tagacha), `<SubscriptionsCard />` profilda; yangi e'lon chiqsa bot yozadi |
| `referral` | (sahifa yo'q) | `<InviteCard />` profilda (shaxsiy havola, sanoq), `useClaimReferral` RootLayout'da (`?ref=<kod>` bir marta) |
| `profile` → `/u/:id` | `/u/:id` | Ochiq haydovchi/yo'lovchi sahifasi (telefonsiz): rasm, mashina rasmlari, reyting, belgilar; profilda `<AvatarPicker />` (ism qatorida, 96px) va `<PhotosCard />` (faqat haydovchi: mashina rasmlari) |
| `availability` | (sahifa yo'q) | `<FreeNowCard />` haydovchi bosh sahifasida ("Hozir böşman": hudud, joylar, muddat), `<FreeDrivers />` yo'lovchi qidiruvida (bo'sh haydovchilar telefoni bilan) |
| `support` | (sahifa yo'q) | `<SupportCard />` — "Loyihani qöllab-quvvatlaş" kartasi (`GET /v1/support`), bosh sahifa pastida va profilda; admin o'chirsa ko'rinmaydi |

- **Qayta joylash**: yopilgan e'londa tugma → `navigate('/new', { state: { repeat: listing } })`; `CreateListingPage` `location.state.repeat` dan boshlang'ich qiymat oladi (sana/vaqt emas).
- **Qidiruv filtrlari**: soat, jins, tasdiq, mashina, qulayliklar, poçta — `SearchPage`da «Qöşimça filtrlar» tugmasi ostida yig'ilgan (yopiq; tanlangani bo'lsa soni chiqadi va ochiq boshlanadi).
- **Ulashish**: `useShareListing()` (`listings/model/share.ts`) — `t.me/share/url` + `t.me/<bot>?start=l_<id>`; yangi e'londan keyin `state.created` banneri.
- **Doimiy reys**: `listings/api/recurring.ts`, `WeekdayPicker`, `RecurringList` ("E'lonlarim" tepasida); formada "Bir marta / Doimiy reys".
- **Baho belgilari**: `listings/model/ratingTags.ts` (backend bilan bir xil), `RateUserSheet` — erkin matn yo'q.
- **Litsenziya**: tasdiqlash = hujjatlar + taksi litsenziyasi (bitta «Tasdiqlaş»); `licensed` maydoni backend'da `verified` bilan birga yoqiladi, UI'da alohida belgi ko'rsatilmaydi.
- **Admin foydalanuvchi sahifasi** `/admin/users/:id` (`AdminUserPage`, `GET /admin/users/{id}`): profil, 12 ta sanoq, kim qanday baho bergan (yulduz + belgilar), unga qarshi shikoyatlar, e'lonlari; `BlockControls` (bloklash/rasm o'chirish) ro'yxatda ham, sahifada ham.
- **Admin → foydalanuvchiga yozish**: `AdminUserPage`da «Bot orqali yoziş» (`MessageUserSheet`: suhbat + `POST /admin/inbox/{tg}/reply`, «Xabarlar»ga tushadi) va «Telegram'da oçiş» (username bo'lsa `t.me/<username>`; bo'lmasa `POST /admin/inbox/{tg}/mention` — bot adminga ismni `tg://user?id=` havola qilib yuboradi, Telegram uni ochadi).
- **Admin «Xabarlar»** (`InboxTab`): botga yozganlar ro'yxati (30 s polling) → suhbat → javob (`POST /admin/inbox/{id}/reply`, bot yetkazadi).
- **Baho/shikoyat**: `RateUserSheet` ("Topdim → Safar orqali" dan keyin), `ReportSheet` e'lon sahifasida; `ContactActions` bosilganda `POST /listings/{id}/contact`.

### Dizayn

- Doim to'q palitra (`global.css`): fon `#0f1115`, kartalar `--color-section-bg`, sariq aksent `--color-accent` (tugmada qora yozuv), katta raqamlar (vaqt 28–34px). Yorug' rejim va Telegram mavzusi ishlatilmaydi.
- Bosh sahifa — qidiruv birinchi: "Qayoqqa boramiz?", `RouteFields` + `DateChips` + Qidiriş, tezkor amallar, yaqin e'lonlar.
- Tumanlar: `shared/config/districts.ts` AVTOMATIK yaratiladi (`back-echo-master/scripts/gen_districts.py`) — qo'lda tahrirlamang.
- Sahifa: `<Page title withBottomBar>` (oq sticky header) + `<Section icon title>` kartalari + `<BottomBar>` (katta sariq tugma). Telegram MainButton ishlatilmaydi.
- Tanlovlar — `Chip`/`ChipRow`, qulayliklar — `AmenityPicker` (`grid` formada, `scroll` qidiruvda), ikonlar — `lucide-react`.
- Katalog kodlari: `shared/config/catalog.ts` (backend bilan bir xil).

### Imlo

O'zbekcha UI matnlari **2026-yilgi yangi lotin alifbosida**: `oʻ→ö`, `gʻ→ğ`, `sh→ş`, `ch→ç`, tutuq belgisi `ʼ` (U+02BC): "eʼlon", "yölovçi", "Toşkent", "qönğiroq". Yangi kalit qo'shganda shu imloga amal qil (kod izohlari odatdagidek).

- API xatolari: backend `detail`ga kod yozadi → `ApiError.code` → `useErrorMessage()` → `apiErrors.<kod>` tarjimasi.
- Viloyat kodlari `listings/model/types.ts` (`REGIONS`) backend'dagi `internal/entity/region.go` bilan bir xil bo'lishi shart; nomlari `regions.*`.
- Telefon: `requestPhone()` (Telegram 6.9+) formani to'ldiradi; qo'ng'iroq `tel:` + nusxalash + Telegram profil zaxira.
- `../dev.sh` Mini App'ni build qilib `vite preview` bilan beradi (Telegram'da tez ochiladi; `/v1` proxy `preview`da ham bor). Kod o'zgarishini darhol ko'rish — `../dev.sh --hot`. Mock (`VITE_MOCK_TELEGRAM`) faqat dev serverda ishlaydi.
- Dev: `.env.local`da `VITE_MOCK_TELEGRAM=true`, `VITE_MOCK_USER_ID=<id>` → `tma dev:<id>` (backend `dev_auth`, faqat local). Ikki xil ID bilan haydovchi/yo'lovchini sinash mumkin.
- `SegmentedControl`, `Field/Select/Textarea` — `shared/ui`.

---

# Telegram Mini App shabloni

Yangi mini app shu repodan boshlanadi. Kod yozishdan oldin shu faylni o'qi va qoidalarga amal qil.

## Stack

| Vazifa | Kutubxona |
| --- | --- |
| UI | React 19 + TypeScript 6 (strict) |
| Build | Vite 8 |
| Server holati (API, cache) | TanStack Query v5 |
| Client holati | Zustand v5 (`persist` — localStorage) |
| Routing | React Router v7 (`createBrowserRouter`, route `lazy`) |
| HTTP | axios (yagona instance: `shared/api/client.ts`) |
| Ko'p tillilik | i18next + react-i18next (uz, ru, en; kalitlar tiplangan) |
| Telegram | `telegram-web-app.js` (index.html) + o'z wrapper'imiz `shared/lib/telegram` |
| Stil | CSS Modules + CSS o'zgaruvchilar (dizayn tokenlari) |

## Buyruqlar

```bash
npm install
cp .env.example .env.local   # birinchi marta
npm run dev       # http://localhost:5173 (host: true — tunnel uchun)
npm run build     # tsc -b && vite build
npm run lint
npm run preview
npm run gen:feature <nom>   # yangi feature skeleti (kebab-case: orders, order-items)
```

Telegram ichida test: `npx cloudflared tunnel --url http://localhost:5173` (yoki ngrok) → BotFather'da Mini App URL'ini shu HTTPS manzilga qo'y.

## Env (`.env.local`)

| O'zgaruvchi | Ma'nosi |
| --- | --- |
| `VITE_API_URL` | Backend manzili. Default — `http://localhost:8000/api` |
| `VITE_BOT_USERNAME` | Bot username, `@` siz |
| `VITE_MOCK_TELEGRAM` | `true` — brauzerda (Telegram'siz) mock user. Faqat dev'da ishlaydi |

Env faqat `shared/config/env.ts` orqali o'qiladi. Yangi o'zgaruvchi: `.env.example` + `src/vite-env.d.ts` + `env.ts` — uchalasiga qo'sh.

## Papka strukturasi

```
mini-app-shablon/
├── index.html                  # Telegram SDK script shu yerda (React'dan oldin)
├── vite.config.ts              # @ alias, dev server (host, allowedHosts)
├── tsconfig.app.json           # strict, paths: @/* -> src/*
├── .env.example
├── eslint.config.js          # + arxitektura qoidalari (import chegaralari)
├── scripts/new-feature.mjs   # npm run gen:feature
├── CLAUDE.md
└── src/
    ├── main.tsx                # initTelegram() -> i18n -> global.css -> <App/>
    ├── vite-env.d.ts           # import.meta.env tiplari
    │
    ├── app/                    # ILOVA QATLAMI: hamma narsani bir-biriga ulaydi
    │   ├── App.tsx             # AppProviders + RouterProvider
    │   ├── providers/
    │   │   ├── AppProviders.tsx    # hamma global provider'lar yig'indisi
    │   │   ├── QueryProvider.tsx   # QueryClientProvider
    │   │   └── ThemeProvider.tsx   # <html data-theme>, Telegram header/fon rangi
    │   ├── router/
    │   │   ├── router.tsx      # feature route'larini yig'adi
    │   │   ├── RouteError.tsx  # 404 / kutilmagan xato sahifasi
    │   │   └── index.ts
    │   ├── layouts/
    │   │   ├── RootLayout.tsx  # pastki tab nav, BackButton, offline banner
    │   │   └── RootLayout.module.css
    │   └── styles/
    │       └── global.css      # dizayn tokenlari (light/dark/telegram), reset
    │
    ├── features/               # BIZNES FUNKSIYALAR — har biri mustaqil modul
    │   ├── home/
    │   │   ├── pages/HomePage.tsx
    │   │   ├── routes.ts
    │   │   └── index.ts        # ochiq API
    │   ├── settings/           # mavzu va til tanlash
    │   │   ├── components/{ThemeSwitcher,LanguageSwitcher,SegmentedControl}.tsx
    │   │   ├── pages/SettingsPage.tsx
    │   │   ├── routes.ts
    │   │   └── index.ts
    │   └── <nom>/              # npm run gen:feature <nom> yaratadigan struktura
    │       ├── api/
    │       │   ├── <nom>.api.ts      # faqat HTTP funksiyalar
    │       │   └── <nom>.queries.ts  # query key factory, queryOptions, hook'lar, mutation
    │       ├── model/
    │       │   ├── types.ts          # backend tiplari, DTO, params
    │       │   └── <nom>.store.ts    # (ixtiyoriy) zustand: faqat UI holati
    │       ├── components/
    │       ├── pages/<Nom>Page.tsx   # default export
    │       ├── routes.ts
    │       └── index.ts              # ochiq API
    │
    └── shared/                 # QAYTA ISHLATILADIGAN, biznesdan xoli kod
        ├── api/
        │   ├── client.ts       # axios: baseURL, Authorization: tma <initData>, Accept-Language
        │   ├── query-client.ts # QueryClient default'lari (staleTime, retry, ...)
        │   ├── errors.ts       # ApiError, toApiError
        │   ├── types.ts        # PaginatedResponse, PaginationParams
        │   └── index.ts
        ├── config/
        │   ├── env.ts          # env o'zgaruvchilar
        │   ├── paths.ts        # hamma route yo'llari
        │   └── index.ts
        ├── hooks/              # umumiy hook'lar (ro'yxat pastda)
        ├── i18n/
        │   ├── config.ts       # SUPPORTED_LANGUAGES, DEFAULT_LANGUAGE, LANGUAGE_LABELS, INTL_LOCALES
        │   ├── i18n.ts         # init + language store bilan sinxron
        │   ├── i18next.d.ts    # t() kalitlari uchun tiplar
        │   ├── locales/{uz,ru,en}.ts  # uz.ts — asosiy (schema), qolganlari unga mos
        │   └── index.ts
        ├── lib/telegram/
        │   ├── telegram.ts     # tg, isTelegram, initTelegram, getInitData, getTelegramUser, supports
        │   ├── types.ts        # WebApp SDK tiplari
        │   └── index.ts
        ├── store/              # GLOBAL zustand store'lar
        │   ├── theme.store.ts      # mode: light | dark | system
        │   ├── language.store.ts   # language (Telegram language_code'dan aniqlanadi)
        │   └── index.ts
        ├── ui/                 # Button, Card, Input, Page, Spinner, PageLoader, ErrorState, EmptyState
        ├── utils/              # cn, formatNumber, formatPrice, formatDate, formatPhone
        └── types/              # ID, Nullable
```

## Qatlam qoidalari (eng muhim)

Import faqat yuqoridan pastga yo'naladi:

```
app  →  features  →  shared
```

1. `shared` hech qachon `features` yoki `app`dan import qilmaydi.
2. `features` `app`dan import qilmaydi. Route yo'llari kerak bo'lsa — `@/shared/config` (`paths`).
3. Feature boshqa feature'dan **faqat `index.ts` orqali** import qiladi: `import { ordersQueries } from '@/features/orders'`. Ichki faylga (`@/features/orders/api/...`) to'g'ridan-to'g'ri kirma.
4. Feature ichida nisbiy import (`../api/...`), tashqarida `@/` alias.
5. Bir kod 2+ feature'da kerak bo'lsa — `shared`ga ko'chir.
6. Har papkada `index.ts` (barrel) — tashqariga nima ochiqligini belgilaydi.

Bu qoidalar `eslint.config.js`da majburiy — buzilsa `npm run lint` xato beradi:
- `shared` → `@/features/*`, `@/app/*` import taqiqlangan;
- `features` → `@/app/*` va boshqa feature ichki fayli (`@/features/x/...`) taqiqlangan;
- `axios` faqat `src/shared/api/` ichida;
- `window.Telegram` faqat `src/shared/lib/telegram/` ichida.

Lint qoidasini o'chirib yoki `eslint-disable` qo'yib chetlab o'tma — kodni to'g'ri qatlamga ko'chir.

## Yangi feature qo'shish (qadamma-qadam)

**Avval generator:** `npm run gen:feature orders`. U `src/features/orders/` skeletini (api, model, pages, routes, index) yaratadi va `paths.ts`, `router.tsx`, `uz/ru/en.ts`ga avtomatik qo'shadi (`// @gen:*` markerlari orqali — ularni o'chirma). Keyin faqat tiplar, endpoint va tarjimalarni to'ldirasan.

Qo'lda qilish kerak bo'lsa (generator yaratadigan struktura bilan bir xil):

1. `src/features/<nom>/` yarat: `api/`, `model/`, `components/`, `pages/`, `routes.ts`, `index.ts`.
2. `model/types.ts` — backend tiplari va DTO.
3. `api/<nom>.api.ts` — faqat `api` (axios) chaqiruvlari, `signal` qabul qiladi.
4. `api/<nom>.queries.ts` — `<nom>Keys` factory, `queryOptions`, `use...Query`, `use...Mutation`.
5. Kerak bo'lsa `model/<nom>.store.ts` — faqat UI holati.
6. `pages/XPage.tsx` — **default export** (route `lazy` uchun).
7. Yo'lni `shared/config/paths.ts` ga qo'sh.
8. `routes.ts`:
   ```ts
   export const ordersRoutes: RouteObject[] = [
     { path: paths.orders, lazy: async () => ({ Component: (await import('./pages/OrdersPage')).default }) },
   ]
   ```
9. `index.ts` dan `ordersRoutes` ni eksport qil va `app/router/router.tsx` dagi `children`ga qo'sh.
10. Tarjimalarni `uz.ts` → `ru.ts` → `en.ts` ga qo'sh (`orders: { ... }`).
11. Tab kerak bo'lsa — `RootLayout.tsx` dagi `TABS`.

## Holat (state) qoidalari

| Ma'lumot turi | Qayerda | Misol |
| --- | --- | --- |
| Serverdan kelgan | **TanStack Query** | ro'yxatlar, profil, buyurtmalar |
| Global UI / sozlama | **Zustand** `shared/store` | mavzu, til, savat |
| Feature UI holati | **Zustand** `features/x/model` | filter, qidiruv matni, tanlanganlar |
| Bitta komponent ichida | `useState` | modal ochiq/yopiq |
| URL'da bo'lishi kerak | route params / search params | `id`, sahifa raqami |

- Server ma'lumotini **hech qachon** zustand'ga nusxalama — cache ikkiga bo'linadi.
- Zustand'dan **selector bilan** o'qi: `useStore((s) => s.search)`. Butun store'ni `useStore()` qilib olma — ortiqcha re-render.
- Saqlanishi kerak bo'lsa — `persist` middleware, `name: 'app-<nom>'`.
- React'dan tashqarida (interceptor, util): `useXStore.getState()`.

## TanStack Query qoidalari (ortiqcha so'rovni kamaytirish)

Default'lar (`shared/api/query-client.ts`): `staleTime: 60s`, `gcTime: 5min`, `refetchOnWindowFocus: false`, 4xx'da retry yo'q, boshqa xatoda 2 marta.

- Query key **faqat** factory'dan: `ordersKeys.list(params)`. Qo'lda massiv yozma.
- So'rov parametrlari **key ichida** bo'lishi shart (aks holda cache noto'g'ri).
- `queryOptions()` bilan yoz — `useQuery`, `prefetchQuery`, `ensureQueryData`da bir xil.
- Qidiruv/filter: `useDebounce` + `placeholderData: keepPreviousData`.
- Detail sahifa: ro'yxat cache'idan `initialData` (`queryClient.getQueriesData({ queryKey: xKeys.lists() })` dan topib).
- Link'da `onTouchStart` → `queryClient.prefetchQuery(xQueries.detail(id))`.
- Kam o'zgaradigan ma'lumot (spravochnik, kategoriya): query'da `staleTime: Infinity` yoki bir necha daqiqa.
- Mutation'dan keyin: `setQueryData` (aniq bo'lsa) yoki `invalidateQueries({ queryKey: xKeys.lists() })`.
- `queryFn` `signal`ni API'ga uzatadi — sahifadan chiqilsa so'rov bekor bo'ladi.
- Infinite scroll: `useInfiniteQuery` + `useIntersectionObserver`.

## API

- Hamma so'rov `shared/api/client.ts` dagi `api` orqali. Komponentda `axios`/`fetch` chaqirma.
- Har so'rovga avtomatik: `Authorization: tma <initData>`, `Accept-Language: <til>`.
- **Backend `initData`ni bot token bilan HMAC orqali tekshirishi shart.** `initDataUnsafe`ga (frontend'dagi user) ishonib bo'lmaydi — faqat UI uchun.
- Xatolar `ApiError` ga aylanadi: `error.status`, `error.isUnauthorized`, `error.message`.
- Backend javob formati boshqacha bo'lsa — `shared/api/types.ts` ni moslashtir.

## Mavzu (dark mode)

- Rejimlar: `light`, `dark`, `system`. Default — `system`.
- `system` + Telegram ichida → Telegram `themeParams` ranglari (`--tg-theme-*`). Brauzerda → OS mavzusi.
- `ThemeProvider` `<html data-theme="light|dark">` qo'yadi va Telegram header/fon rangini moslaydi.
- Komponent stillarida **faqat** tokenlar: `var(--color-bg)`, `--color-text`, `--color-hint`, `--color-link`, `--color-button`, `--color-button-text`, `--color-secondary-bg`, `--color-section-bg`, `--color-destructive`, `--radius`. Hex rang yozma.
- Yangi token: `global.css` dagi uchala blokka qo'sh (light, dark, `data-tg-theme`).
- JS'da: `const { theme, isDark, mode, setMode } = useTheme()`.

## Ko'p tillilik (i18n)

- Tillar: `uz` (default), `ru`, `en`. Birinchi kirishda Telegram `language_code`dan aniqlanadi, keyin tanlov saqlanadi.
- Matn: `const { t } = useTranslation()` → `t('settings.title')`, `t('home.greeting', { name })`. Kalitlar tiplangan — xato kalit TS xatosi beradi.
- **UI'da qattiq yozilgan matn bo'lmasin.** Hammasi `locales/`da.
- Yangi kalit: avval `uz.ts` (u schema), keyin `ru.ts`, `en.ts` — biri yetishmasa TS xato beradi.
- Kalitlar feature bo'yicha: `common`, `nav`, `errors`, `<feature>`.
- Til o'zgartirish: `useLanguage().setLanguage('ru')` — i18n, `<html lang>` va `Accept-Language` o'zi yangilanadi.
- Yangi til: `config.ts` dagi `SUPPORTED_LANGUAGES`, `LANGUAGE_LABELS`, `INTL_LOCALES` + `locales/<til>.ts` + `locales/index.ts`.
- Son/sana/narx: `formatNumber`, `formatDate`, `formatPrice` (`shared/utils`) — joriy tilga mos.

## Telegram

- SDK'ga to'g'ridan-to'g'ri `window.Telegram` orqali kirma — `@/shared/lib/telegram` yoki hook'lar.
- `isTelegram` — Telegram ichidami (`initData` bor). Brauzerda hamma hook xavfsiz no-op.
- Yangi SDK metodi: avval `lib/telegram/types.ts`ga tip, eski versiyalar uchun `supports('7.x')` tekshiruvi.
- Native tugmalar faqat hook orqali (unmount'da o'zi tozalanadi):
  - `useBackButton(onBack, visible)` — `RootLayout`da tab bo'lmagan sahifalar uchun allaqachon ulangan.
  - `useMainButton({ text, onClick, visible, disabled, loading })`.
- Deep link parametri: `useTelegram().startParam` (`t.me/<bot>/<app>?startapp=XXX`).
- Router — `BrowserRouter` (Telegram URL hash'ga `#tgWebAppData` yozadi, HashRouter bilan to'qnashadi). Hosting'da SPA fallback sozla (hamma yo'l → `index.html`).

## Umumiy hook'lar (`@/shared/hooks`)

| Hook | Vazifa |
| --- | --- |
| `useTelegram()` | `tg`, `isTelegram`, `user`, `startParam`, `platform`, `version` |
| `useTelegramColorScheme()` | Telegram/OS mavzusi (reaktiv) |
| `useBackButton(onBack, visible)` | Telegram "Orqaga" tugmasi |
| `useMainButton(opts)` | Telegram asosiy pastki tugma |
| `useHaptic()` | `impact`, `success`, `error`, `warning`, `selection` |
| `useClosingConfirmation(enabled)` | Yopishdan oldin tasdiq (saqlanmagan forma) |
| `useTheme()` | `mode`, `setMode`, `theme`, `isDark` |
| `useLanguage()` | `language`, `setLanguage` |
| `useDebounce(value, ms)` | Qidiruv uchun kechiktirish |
| `useToggle(initial)` | `value`, `toggle`, `on`, `off` |
| `useLocalStorage(key, init)` | `[value, set, remove]` |
| `useClipboard()` | `copy(text)`, `copied` |
| `useOnlineStatus()` | Internet bormi |
| `useMediaQuery(query)` | CSS media query natijasi |
| `useIntersectionObserver(cb, enabled)` | Infinite scroll uchun `ref` |
| `usePhoneLinks()` | Telegram ichida `tel:` havolalar: Android — `openLink`, iOS — `window.open(_blank)` (Telegram iOS tel: ni faqat yangi oyna orqali uzatadi); 1.5 s ichida ochilmasa raqam nusxalanib ko'rsatma chiqadi (RootLayout'da ulangan) |

Yangi umumiy hook: `shared/hooks/useX.ts` + `index.ts`ga eksport + shu jadvalga qator. Faqat bitta feature'ga kerak bo'lsa — o'sha feature ichida `hooks/` papkada.

## Kod uslubi

- Komponent fayli — `PascalCase.tsx`, hook — `useCamelCase.ts`, store — `x.store.ts`, API — `x.api.ts`, query — `x.queries.ts`.
- Sahifalar — `export default` (lazy route uchun). Qolgan hamma narsa — named export.
- Stil: komponent yonida `X.module.css`. Inline style faqat juda kichik holatda.
- Ichki callback'ni effect'da ishlatish — `useEffectEvent` (namuna: `useMainButton`).
- Har UI holatini ko'rsat: `isPending` → `PageLoader`, `isError` → `ErrorState` (retry bilan), bo'sh → `EmptyState`.
- Har feature'ga qo'shilganda `npm run lint` va `npm run build` o'tishi shart.

## Shablondan yangi loyiha boshlash

1. Papkani nusxala (yoki `degit`), `package.json` dagi `name`ni o'zgartir.
2. `index.html` dagi `<title>`, `public/favicon.svg`.
3. `.env.local` — `VITE_API_URL`, `VITE_BOT_USERNAME`.
4. Birinchi feature: `npm run gen:feature <nom>`.
5. `global.css` dagi light/dark ranglarini brendga moslab o'zgartir.
6. Backend javob formati va auth'ni `shared/api` da moslashtir.
7. Shu faylni (CLAUDE.md) loyiha ma'lumotlari bilan yangila.

## Eslatmalar

- TypeScript `~6.0.3` ga qotirilgan: `typescript-eslint` hozircha TS 7 ni qo'llamaydi (peer `<6.1`). Ular TS 7 ni qo'llaganda ko'tarish mumkin.

## Sana, vaqt, mashina, xarita (2026-11-06)

- "Bugun/Ertaga/Indinga" chiplari yo'q: forma — katta `Calendar` + `TimePicker` (shared/ui), qidiruv/bosh sahifa — `DateField` (bosilsa `Sheet`da kalendar). Oy/hafta nomlari tarjimada (`calendar.*`), o'zbekcha sana — `formatDay()` (Android WebView'da uz Intl yo'q).
- Mashina: `CAR_MAKES` (shared/config) backend `entity.CarMakes` bilan bir xil. Haydovchi — `CarSelect`, yo'lovchi — `CarWishPicker` (marka = istalgan modeli).
- Xarita: Leaflet + OpenStreetMap, faqat `PickupMap` ichida dinamik yuklanadi (alohida chunk).
- "Topdim": `FoundSheet` (sabab → e'lon yopiladi → `RateAppSheet`).
- Kirill (`uz-Cyrl`) tarjimasi `uz.ts`dan avtomatik — yangi matn faqat uz/ru/en ga yoziladi.
