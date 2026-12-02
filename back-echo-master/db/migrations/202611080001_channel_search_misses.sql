-- Modify "listings" table: kanalga joylangan xabar (yopilganda tahrirlanadi)
ALTER TABLE "public"."listings" ADD COLUMN "channel_message_id" bigint NULL;
-- Create "search_misses" table: natijasiz qidiruvlar — qayerda talab bor, e'lon yo'q
CREATE TABLE "public"."search_misses" (
  "id" bigserial NOT NULL,
  "profile_id" uuid NULL,
  "kind" text NOT NULL,
  "from_region" text NOT NULL,
  "to_region" text NOT NULL,
  "from_district" text NOT NULL DEFAULT '',
  "to_district" text NOT NULL DEFAULT '',
  "date" date NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "search_misses_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create index "search_misses_created_idx" to table: "search_misses"
CREATE INDEX "search_misses_created_idx" ON "public"."search_misses" ("created_at" DESC);
-- Modify "listings" table: olib ketish manzili matn ko'rinishida (xaritadan avtomatik yoki qo'lda)
ALTER TABLE "public"."listings" ADD COLUMN "pickup_address" text NOT NULL DEFAULT '';
