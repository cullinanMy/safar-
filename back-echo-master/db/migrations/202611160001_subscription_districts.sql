-- Modify "subscriptions" table: tumanlar (ixtiyoriy; xabar viloyat bo'yicha ketadi, tuman ko'rsatish uchun)
ALTER TABLE "public"."subscriptions" ADD COLUMN "from_district" text NOT NULL DEFAULT '', ADD COLUMN "to_district" text NOT NULL DEFAULT '';
