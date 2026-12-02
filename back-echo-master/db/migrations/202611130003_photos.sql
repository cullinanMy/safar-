-- Create "photos" table: profil rasmi va mashina rasmlari. Fayllarning o'zi diskda (MEDIA_DIR), bazada faqat yozuv.
CREATE TABLE "public"."photos" (
  "id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "content_type" text NOT NULL,
  "size" integer NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "photos_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "photos_kind_check" CHECK (kind = ANY (ARRAY['avatar'::text, 'car'::text]))
);
-- Create index "photos_profile_idx" to table: "photos"
CREATE INDEX "photos_profile_idx" ON "public"."photos" ("profile_id", "kind", "created_at");
-- Modify "profiles" table: joriy profil rasmi (e'lonlarda ko'rinadi)
ALTER TABLE "public"."profiles" ADD COLUMN "avatar_id" uuid NULL;
