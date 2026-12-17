-- Yuk oshganda sekinlashadigan so'rovlar uchun indekslar (foydalanuvchi 5-10 mingdan oshganda sezilardi).
-- Hammasi IF NOT EXISTS: bo'sh bazada ham, ishlab turganida ham xavfsiz.

-- Qo'ng'iroqcha ro'yxati: foydalanuvchi bo'yicha, yangilari birinchi (o'qilmaganlar soni uchun notifications_unread_idx bor)
CREATE INDEX IF NOT EXISTS "notifications_profile_created_idx" ON "public"."notifications" ("profile_id", "created_at" DESC);

-- Faol e'lonlar: bosh sahifa ("yaqin e'lonlar", viloyatsiz), muddati o'tganlarni yopish (housekeeping),
-- faqat "qayerga" tanlangan qidiruv — mavjud listings_search_idx bular uchun to'liq ishlamaydi
CREATE INDEX IF NOT EXISTS "listings_active_departs_idx" ON "public"."listings" ("kind", "departs_at") WHERE status = 'active';
CREATE INDEX IF NOT EXISTS "listings_active_to_region_idx" ON "public"."listings" ("kind", "to_region", "departs_at") WHERE status = 'active';

-- Shikoyatlar: admin foydalanuvchi sahifasi (unga qarshi), kunlik limit (o'zi qilgan)
CREATE INDEX IF NOT EXISTS "reports_target_idx" ON "public"."reports" ("target_id", "created_at" DESC);
CREATE INDEX IF NOT EXISTS "reports_reporter_idx" ON "public"."reports" ("reporter_id", "created_at" DESC);

-- Baholar: foydalanuvchi sahifasida "oxirgilari birinchi"
CREATE INDEX IF NOT EXISTS "ratings_to_created_idx" ON "public"."ratings" ("to_profile_id", "created_at" DESC);

-- Admin: foydalanuvchilar ro'yxati sana bo'yicha
CREATE INDEX IF NOT EXISTS "profiles_created_idx" ON "public"."profiles" ("created_at" DESC);

-- "Hozir bo'shman": muddati o'tganlarni tozalash
CREATE INDEX IF NOT EXISTS "driver_availability_until_idx" ON "public"."driver_availability" ("until");
