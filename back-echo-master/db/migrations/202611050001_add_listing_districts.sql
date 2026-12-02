-- Modify "listings" table
ALTER TABLE "public"."listings" ADD COLUMN "from_district" text NOT NULL DEFAULT '', ADD COLUMN "to_district" text NOT NULL DEFAULT '';
