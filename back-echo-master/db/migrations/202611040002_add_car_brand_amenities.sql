-- Modify "profiles" table
ALTER TABLE "public"."profiles" ADD COLUMN "car_brand" text NOT NULL DEFAULT '', ADD COLUMN "amenities" text[] NOT NULL DEFAULT '{}';
-- Modify "listings" table
ALTER TABLE "public"."listings" ADD COLUMN "amenities" text[] NOT NULL DEFAULT '{}';
-- Create index "listings_amenities_idx" to table: "listings"
CREATE INDEX "listings_amenities_idx" ON "public"."listings" USING GIN ("amenities");
