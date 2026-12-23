CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE auth_sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    user_agent TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Telegram Mini App foydalanuvchilari (initData orqali kiradi, parol yo'q).
CREATE TABLE profiles (
    id UUID PRIMARY KEY,
    telegram_id BIGINT NOT NULL UNIQUE,
    first_name TEXT NOT NULL DEFAULT '',
    last_name TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    language_code TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL DEFAULT '' CHECK (role IN ('', 'driver', 'passenger')),
    phone TEXT NOT NULL DEFAULT '',
    car_model TEXT NOT NULL DEFAULT '',
    car_brand TEXT NOT NULL DEFAULT '',
    amenities TEXT[] NOT NULL DEFAULT '{}',
    -- Admin tomonidan bloklangan: e'lon bera olmaydi, e'lonlari ko'rinmaydi
    blocked_at TIMESTAMPTZ NULL,
    -- Foydalanuvchiga ko'rinadigan bloklash sababi
    blocked_reason TEXT NOT NULL DEFAULT '',
    -- Ism ilovada tahrirlangan: Telegram'dagi ism ustidan yozilmaydi
    name_locked BOOLEAN NOT NULL DEFAULT FALSE,
    -- Jinsi: '' (ko'rsatilmagan) | male | female
    gender TEXT NOT NULL DEFAULT '' CHECK (gender IN ('', 'male', 'female')),
    verified BOOLEAN NOT NULL DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    licensed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- E'lonlar: haydovchi taklifi (offer) yoki yo'lovchi so'rovi (request).
CREATE TABLE listings (
    id UUID PRIMARY KEY,
    owner_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('offer', 'request')),
    from_region TEXT NOT NULL,
    from_place TEXT NOT NULL DEFAULT '',
    to_region TEXT NOT NULL,
    to_place TEXT NOT NULL DEFAULT '',
    departs_at TIMESTAMPTZ NOT NULL,
    seats SMALLINT NOT NULL CHECK (seats BETWEEN 1 AND 8),
    price BIGINT NOT NULL DEFAULT 0 CHECK (price >= 0),
    comment TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'closed')),
    amenities TEXT[] NOT NULL DEFAULT '{}',
    -- Tuman yoki viloyatga bo'ysunuvchi shahar kodi; '' = butun viloyat
    from_district TEXT NOT NULL DEFAULT '',
    to_district TEXT NOT NULL DEFAULT '',
    -- Yo'lovchi o'zi emas, pochta/posilka jo'natadi
    parcel BOOLEAN NOT NULL DEFAULT FALSE,
    -- Buyurtma: qaysi mashinalar mos (marka yoki model kodlari); bo'sh = istalgan
    car_brands TEXT[] NOT NULL DEFAULT '{}',
    -- Buyurtma: olib ketish nuqtasi (xaritadan)
    pickup_lat DOUBLE PRECISION NULL,
    pickup_lng DOUBLE PRECISION NULL,
    -- Manzil matni: "Yunusobod, Amir Temur ko'chasi" yoki yo'lovchi yozgan mo'ljal
    pickup_address TEXT NOT NULL DEFAULT '',
    -- found_safar | found_other | cancelled | admin
    close_reason TEXT NOT NULL DEFAULT '',
    -- Telegram kanalidagi xabar (yopilganda "YOPILDI" deb tahrirlanadi)
    channel_message_id BIGINT NULL,
    -- Safardan keyin "Bo'ldimi?" so'rovi yuborilgan vaqt (NULL = hali yo'q)
    followup_sent_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX listings_search_idx ON listings (kind, status, from_region, to_region, departs_at);
CREATE INDEX listings_owner_idx ON listings (owner_id, created_at DESC);
CREATE INDEX listings_amenities_idx ON listings USING GIN (amenities);

-- Admin sozlamalari (masalan, qo'llab-quvvatlash kartasi): kalit -> JSON
CREATE TABLE app_settings (
    key TEXT PRIMARY KEY,
    value JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Ilovaga baho (1-5) va fikr; e'lonni "Topdim" deb yopganda ham so'raladi
CREATE TABLE feedback (
    id UUID PRIMARY KEY,
    profile_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    listing_id UUID NULL REFERENCES listings (id) ON DELETE SET NULL,
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX feedback_created_idx ON feedback (created_at DESC);

-- Natijasiz qidiruvlar: qaysi yo'nalishda talab bor-u, e'lon yo'q (admin panel)
CREATE TABLE search_misses (
    id BIGSERIAL PRIMARY KEY,
    profile_id UUID NULL REFERENCES profiles (id) ON DELETE SET NULL,
    kind TEXT NOT NULL,
    from_region TEXT NOT NULL,
    to_region TEXT NOT NULL,
    from_district TEXT NOT NULL DEFAULT '',
    to_district TEXT NOT NULL DEFAULT '',
    date DATE NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX search_misses_created_idx ON search_misses (created_at DESC);

-- Kim qaysi e'lon egasiga qo'ng'iroq/yozish tugmasini bosgan: baholashda "kim bilan ketdingiz?" uchun
CREATE TABLE contacts (
    id BIGSERIAL PRIMARY KEY,
    listing_id UUID NOT NULL REFERENCES listings (id) ON DELETE CASCADE,
    viewer_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (listing_id, viewer_id)
);

CREATE INDEX contacts_viewer_idx ON contacts (viewer_id, created_at DESC);
CREATE INDEX contacts_listing_idx ON contacts (listing_id, created_at DESC);

-- Safardan keyin bir-birini baholash (1-5), bitta e'lon uchun bir marta
CREATE TABLE ratings (
    id UUID PRIMARY KEY,
    from_profile_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    to_profile_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    listing_id UUID NULL REFERENCES listings (id) ON DELETE SET NULL,
    stars SMALLINT NOT NULL CHECK (stars BETWEEN 1 AND 5),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (from_profile_id, listing_id)
);

CREATE INDEX ratings_to_idx ON ratings (to_profile_id);

-- Shikoyatlar: admin ko'rib chiqadi
CREATE TABLE reports (
    id UUID PRIMARY KEY,
    reporter_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    target_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    listing_id UUID NULL REFERENCES listings (id) ON DELETE SET NULL,
    -- fake | wrong_phone | rude | no_show | other
    reason TEXT NOT NULL,
    comment TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ NULL
);

CREATE INDEX reports_status_idx ON reports (status, created_at DESC);

CREATE TABLE verifications (
    id UUID PRIMARY KEY,
    profile_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'pending', 'approved', 'rejected')),
    file_ids TEXT[] NOT NULL DEFAULT '{}',
    reject_reason TEXT NOT NULL DEFAULT '',
    photos_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ,
    reviewed_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX verifications_one_open_idx ON verifications (profile_id) WHERE status IN ('draft', 'pending');

CREATE TABLE subscriptions (
    id UUID PRIMARY KEY,
    profile_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('offer', 'request')),
    from_region TEXT NOT NULL,
    to_region TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (profile_id, kind, from_region, to_region)
);

CREATE TABLE notifications (
    id UUID PRIMARY KEY,
    profile_id UUID NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE verification_files (
    id UUID PRIMARY KEY,
    verification_id UUID NOT NULL REFERENCES verifications (id) ON DELETE CASCADE,
    content_type TEXT NOT NULL,
    data BYTEA NOT NULL,
    encrypted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE "referral_codes" (
  "profile_id" uuid NOT NULL,
  "code" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("profile_id"),
  CONSTRAINT "referral_codes_code_key" UNIQUE ("code"),
  CONSTRAINT "referral_codes_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "referrals" table: kim kimni olib kelgan (bir odamni faqat bir kishi taklif qilgan bo'ladi)
CREATE TABLE "referrals" (
  "invitee_id" uuid NOT NULL,
  "inviter_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("invitee_id"),
  CONSTRAINT "referrals_invitee_id_fkey" FOREIGN KEY ("invitee_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "referrals_inviter_id_fkey" FOREIGN KEY ("inviter_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "referrals_inviter_idx" to table: "referrals"
CREATE INDEX "referrals_inviter_idx" ON "referrals" ("inviter_id");
CREATE TABLE "recurring_trips" (
  "id" uuid NOT NULL,
  "owner_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "from_region" text NOT NULL,
  "from_district" text NOT NULL DEFAULT '',
  "from_place" text NOT NULL DEFAULT '',
  "to_region" text NOT NULL,
  "to_district" text NOT NULL DEFAULT '',
  "to_place" text NOT NULL DEFAULT '',
  "depart_time" text NOT NULL,
  "weekdays" smallint NOT NULL,
  "seats" integer NOT NULL,
  "price" bigint NOT NULL DEFAULT 0,
  "comment" text NOT NULL DEFAULT '',
  "amenities" text[] NOT NULL DEFAULT '{}',
  "parcel" boolean NOT NULL DEFAULT false,
  "car_brands" text[] NOT NULL DEFAULT '{}',
  "pickup_lat" double precision NULL,
  "pickup_lng" double precision NULL,
  "pickup_address" text NOT NULL DEFAULT '',
  "active" boolean NOT NULL DEFAULT true,
  "asked_for" date NULL,
  "confirmed_for" date NULL,
  "posted_for" date NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "recurring_trips_owner_id_fkey" FOREIGN KEY ("owner_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "recurring_trips_kind_check" CHECK (kind = ANY (ARRAY['offer'::text, 'request'::text])),
  CONSTRAINT "recurring_trips_weekdays_check" CHECK ((weekdays > 0) AND (weekdays < 128))
);
-- Create index "recurring_trips_owner_idx" to table: "recurring_trips"
CREATE INDEX "recurring_trips_owner_idx" ON "recurring_trips" ("owner_id");
-- Create index "recurring_trips_active_idx": kechki so'rov uchun faqat faollar
CREATE INDEX "recurring_trips_active_idx" ON "recurring_trips" ("weekdays") WHERE active;

CREATE TABLE photos (
    id UUID PRIMARY KEY,
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('avatar', 'car')),
    content_type TEXT NOT NULL,
    size INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE profiles ADD COLUMN avatar_id UUID NULL;

ALTER TABLE ratings ADD COLUMN tags TEXT[] NOT NULL DEFAULT '{}';
CREATE TABLE "driver_availability" (
  "profile_id" uuid NOT NULL,
  "region" text NOT NULL,
  "district" text NOT NULL DEFAULT '',
  "seats" integer NOT NULL,
  "until" timestamptz NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("profile_id"),
  CONSTRAINT "driver_availability_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "driver_availability_region_idx" to table: "driver_availability"
CREATE INDEX "driver_availability_region_idx" ON "driver_availability" ("region", "until");
CREATE TABLE "listing_shares" (
  "id" bigserial NOT NULL,
  "listing_id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "listing_shares_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "listings" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "listing_shares_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "listing_shares_created_idx" to table: "listing_shares"
CREATE INDEX "listing_shares_created_idx" ON "listing_shares" ("created_at");
-- Create index "listing_shares_listing_idx" to table: "listing_shares"
CREATE INDEX "listing_shares_listing_idx" ON "listing_shares" ("listing_id");
CREATE TABLE "availability_log" (
  "id" bigserial NOT NULL,
  "profile_id" uuid NOT NULL,
  "region" text NOT NULL,
  "hours" integer NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "availability_log_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "availability_log_created_idx" to table: "availability_log"
CREATE INDEX "availability_log_created_idx" ON "availability_log" ("created_at");
ALTER TABLE subscriptions ADD COLUMN from_district TEXT NOT NULL DEFAULT '', ADD COLUMN to_district TEXT NOT NULL DEFAULT '';

-- Create "support_messages" table: botga yozilgan xabarlar va admin javoblari
CREATE TABLE "support_messages" (
  "id" bigserial NOT NULL,
  "telegram_id" bigint NOT NULL,
  "direction" text NOT NULL,
  "text" text NOT NULL,
  "admin_telegram_id" bigint NOT NULL DEFAULT 0,
  "read_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "support_messages_direction_check" CHECK (direction IN ('in', 'out'))
);
CREATE INDEX "support_messages_chat_idx" ON "support_messages" ("telegram_id", "created_at");
CREATE INDEX "support_messages_unread_idx" ON "support_messages" ("created_at") WHERE direction = 'in' AND read_at IS NULL;

-- Indekslar (202612030001) + avval migratsiyalarda bo'lib schema.sql'ga tushmaganlari
CREATE INDEX verifications_status_idx ON verifications (status, submitted_at DESC);
CREATE INDEX subscriptions_route_idx ON subscriptions (kind, from_region, to_region);
CREATE INDEX notifications_unread_idx ON notifications (profile_id) WHERE read_at IS NULL;
CREATE INDEX photos_profile_idx ON photos (profile_id, kind, created_at);
CREATE INDEX IF NOT EXISTS "notifications_profile_created_idx" ON "notifications" ("profile_id", "created_at" DESC);
CREATE INDEX IF NOT EXISTS "listings_active_departs_idx" ON "listings" ("kind", "departs_at") WHERE status = 'active';
CREATE INDEX IF NOT EXISTS "listings_active_to_region_idx" ON "listings" ("kind", "to_region", "departs_at") WHERE status = 'active';
CREATE INDEX IF NOT EXISTS "reports_target_idx" ON "reports" ("target_id", "created_at" DESC);
CREATE INDEX IF NOT EXISTS "reports_reporter_idx" ON "reports" ("reporter_id", "created_at" DESC);
CREATE INDEX IF NOT EXISTS "ratings_to_created_idx" ON "ratings" ("to_profile_id", "created_at" DESC);
CREATE INDEX IF NOT EXISTS "profiles_created_idx" ON "profiles" ("created_at" DESC);
CREATE INDEX IF NOT EXISTS "driver_availability_until_idx" ON "driver_availability" ("until");

-- Kim qaysi eʼlonni oçib körgan (admin: «Körganlar»); egasi va adminlar yozilmaydi
CREATE TABLE "listing_views" (
  "listing_id" uuid NOT NULL REFERENCES "listings" ("id") ON DELETE CASCADE,
  "viewer_id" uuid NOT NULL REFERENCES "profiles" ("id") ON DELETE CASCADE,
  "first_at" timestamptz NOT NULL DEFAULT now(),
  "last_at" timestamptz NOT NULL DEFAULT now(),
  "views" integer NOT NULL DEFAULT 1,
  PRIMARY KEY ("listing_id", "viewer_id")
);

-- «Hozir böşman»: yölovçi böş haydovçiga qönğiroq qildi
CREATE TABLE "availability_contacts" (
  "driver_id" uuid NOT NULL REFERENCES "profiles" ("id") ON DELETE CASCADE,
  "viewer_id" uuid NOT NULL REFERENCES "profiles" ("id") ON DELETE CASCADE,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("driver_id", "viewer_id")
);
-- «Band böldim»: found_safar | found_other | busy
CREATE TABLE "availability_outcomes" (
  "id" bigserial PRIMARY KEY,
  "profile_id" uuid NOT NULL REFERENCES "profiles" ("id") ON DELETE CASCADE,
  "region" text NOT NULL DEFAULT '',
  "outcome" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX "availability_outcomes_created_idx" ON "availability_outcomes" ("created_at");

-- Qöllanma videolari: kimga qaysi video avtomatik yuborilgan (bir marta)
CREATE TABLE "tutorial_sent" (
  "profile_id" uuid NOT NULL REFERENCES "profiles" ("id") ON DELETE CASCADE,
  "name" text NOT NULL,
  "sent_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("profile_id", "name")
);
