-- Modify "verifications" table: qaror chiqqach rasmlar o'chiriladi, soni qoladi
ALTER TABLE "public"."verifications" ADD COLUMN "photos_count" integer NOT NULL DEFAULT 0;
-- Modify "verification_files" table: bazadagi rasm AES-GCM bilan shifrlangan
ALTER TABLE "public"."verification_files" ADD COLUMN "encrypted" boolean NOT NULL DEFAULT false;
