-- Modify "profiles" table: ism tahrirlangan bo'lsa Telegram'dagi ism ustidan yozmaymiz; bloklash sababi
ALTER TABLE "public"."profiles" ADD COLUMN "name_locked" boolean NOT NULL DEFAULT false, ADD COLUMN "blocked_reason" text NOT NULL DEFAULT '';
-- Modify "listings" table: pochta, kerakli mashinalar, olib ketish nuqtasi, yopish sababi
ALTER TABLE "public"."listings" ADD COLUMN "parcel" boolean NOT NULL DEFAULT false, ADD COLUMN "car_brands" text[] NOT NULL DEFAULT '{}', ADD COLUMN "pickup_lat" double precision NULL, ADD COLUMN "pickup_lng" double precision NULL, ADD COLUMN "close_reason" text NOT NULL DEFAULT '';
-- Create "feedback" table: ilovaga baho va fikrlar
CREATE TABLE "public"."feedback" (
  "id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "listing_id" uuid NULL,
  "rating" smallint NOT NULL,
  "comment" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "feedback_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "feedback_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "public"."listings" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "feedback_rating_check" CHECK ((rating >= 1) AND (rating <= 5))
);
-- Create index "feedback_created_idx" to table: "feedback"
CREATE INDEX "feedback_created_idx" ON "public"."feedback" ("created_at" DESC);
