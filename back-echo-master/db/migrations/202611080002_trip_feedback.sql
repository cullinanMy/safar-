-- Modify "listings" table: safardan keyingi "Bo'ldimi?" so'rovi yuborilgan vaqt
ALTER TABLE "public"."listings" ADD COLUMN "followup_sent_at" timestamptz NULL;
-- Create "contacts" table: kim qaysi e'lon egasiga qo'ng'iroq/yozish tugmasini bosgan
CREATE TABLE "public"."contacts" (
  "id" bigserial NOT NULL,
  "listing_id" uuid NOT NULL,
  "viewer_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "contacts_listing_viewer_key" UNIQUE ("listing_id", "viewer_id"),
  CONSTRAINT "contacts_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "public"."listings" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "contacts_viewer_id_fkey" FOREIGN KEY ("viewer_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "contacts_viewer_idx" to table: "contacts"
CREATE INDEX "contacts_viewer_idx" ON "public"."contacts" ("viewer_id", "created_at" DESC);
-- Create "ratings" table: safardan keyin bir-birini baholash
CREATE TABLE "public"."ratings" (
  "id" uuid NOT NULL,
  "from_profile_id" uuid NOT NULL,
  "to_profile_id" uuid NOT NULL,
  "listing_id" uuid NULL,
  "stars" smallint NOT NULL,
  "comment" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "ratings_from_listing_key" UNIQUE ("from_profile_id", "listing_id"),
  CONSTRAINT "ratings_from_profile_id_fkey" FOREIGN KEY ("from_profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "ratings_to_profile_id_fkey" FOREIGN KEY ("to_profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "ratings_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "public"."listings" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "ratings_stars_check" CHECK ((stars >= 1) AND (stars <= 5))
);
-- Create index "ratings_to_idx" to table: "ratings"
CREATE INDEX "ratings_to_idx" ON "public"."ratings" ("to_profile_id");
-- Create "reports" table: shikoyatlar
CREATE TABLE "public"."reports" (
  "id" uuid NOT NULL,
  "reporter_id" uuid NOT NULL,
  "target_id" uuid NOT NULL,
  "listing_id" uuid NULL,
  "reason" text NOT NULL,
  "comment" text NOT NULL DEFAULT '',
  "status" text NOT NULL DEFAULT 'open',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "resolved_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "reports_reporter_id_fkey" FOREIGN KEY ("reporter_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "reports_target_id_fkey" FOREIGN KEY ("target_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "reports_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "public"."listings" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "reports_status_check" CHECK (status = ANY (ARRAY['open'::text, 'resolved'::text]))
);
-- Create index "reports_status_idx" to table: "reports"
CREATE INDEX "reports_status_idx" ON "public"."reports" ("status", "created_at" DESC);
