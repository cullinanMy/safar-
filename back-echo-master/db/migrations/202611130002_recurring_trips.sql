-- Create "recurring_trips" table: doimiy reys — haydovchi bir marta kiritadi, bot har kuni kechqurun
-- "Ertaga yurasizmi?" deb so'raydi, "Ha" bosilsa e'lon o'zi joylanadi.
CREATE TABLE "public"."recurring_trips" (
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
  CONSTRAINT "recurring_trips_owner_id_fkey" FOREIGN KEY ("owner_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "recurring_trips_kind_check" CHECK (kind = ANY (ARRAY['offer'::text, 'request'::text])),
  CONSTRAINT "recurring_trips_weekdays_check" CHECK ((weekdays > 0) AND (weekdays < 128))
);
-- Create index "recurring_trips_owner_idx" to table: "recurring_trips"
CREATE INDEX "recurring_trips_owner_idx" ON "public"."recurring_trips" ("owner_id");
-- Create index "recurring_trips_active_idx": kechki so'rov uchun faqat faollar
CREATE INDEX "recurring_trips_active_idx" ON "public"."recurring_trips" ("weekdays") WHERE active;
