-- Create "listing_shares" table: e'lon "Ulashish" bosilgan har bir holat (admin statistikasi uchun)
CREATE TABLE "public"."listing_shares" (
  "id" bigserial NOT NULL,
  "listing_id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "listing_shares_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "public"."listings" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "listing_shares_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "listing_shares_created_idx" to table: "listing_shares"
CREATE INDEX "listing_shares_created_idx" ON "public"."listing_shares" ("created_at");
-- Create index "listing_shares_listing_idx" to table: "listing_shares"
CREATE INDEX "listing_shares_listing_idx" ON "public"."listing_shares" ("listing_id");
