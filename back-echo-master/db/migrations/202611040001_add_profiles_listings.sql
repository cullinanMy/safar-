-- Create "profiles" table
CREATE TABLE "public"."profiles" (
  "id" uuid NOT NULL,
  "telegram_id" bigint NOT NULL,
  "first_name" text NOT NULL DEFAULT '',
  "last_name" text NOT NULL DEFAULT '',
  "username" text NOT NULL DEFAULT '',
  "language_code" text NOT NULL DEFAULT '',
  "role" text NOT NULL DEFAULT '',
  "phone" text NOT NULL DEFAULT '',
  "car_model" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "profiles_telegram_id_key" UNIQUE ("telegram_id"),
  CONSTRAINT "profiles_role_check" CHECK (role = ANY (ARRAY[''::text, 'driver'::text, 'passenger'::text]))
);
-- Create "listings" table
CREATE TABLE "public"."listings" (
  "id" uuid NOT NULL,
  "owner_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "from_region" text NOT NULL,
  "from_place" text NOT NULL DEFAULT '',
  "to_region" text NOT NULL,
  "to_place" text NOT NULL DEFAULT '',
  "departs_at" timestamptz NOT NULL,
  "seats" smallint NOT NULL,
  "price" bigint NOT NULL DEFAULT 0,
  "comment" text NOT NULL DEFAULT '',
  "phone" text NOT NULL,
  "status" text NOT NULL DEFAULT 'active',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "listings_owner_id_fkey" FOREIGN KEY ("owner_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "listings_kind_check" CHECK (kind = ANY (ARRAY['offer'::text, 'request'::text])),
  CONSTRAINT "listings_price_check" CHECK (price >= 0),
  CONSTRAINT "listings_seats_check" CHECK ((seats >= 1) AND (seats <= 8)),
  CONSTRAINT "listings_status_check" CHECK (status = ANY (ARRAY['active'::text, 'closed'::text]))
);
-- Create index "listings_owner_idx" to table: "listings"
CREATE INDEX "listings_owner_idx" ON "public"."listings" ("owner_id", "created_at" DESC);
-- Create index "listings_search_idx" to table: "listings"
CREATE INDEX "listings_search_idx" ON "public"."listings" ("kind", "status", "from_region", "to_region", "departs_at");
