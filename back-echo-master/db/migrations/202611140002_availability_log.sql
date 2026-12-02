-- Create "availability_log" table: "Hozir bo'shman" har bosilganda yozuv (statistika: necha marta, qaysi hududda)
CREATE TABLE "public"."availability_log" (
  "id" bigserial NOT NULL,
  "profile_id" uuid NOT NULL,
  "region" text NOT NULL,
  "hours" integer NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "availability_log_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "availability_log_created_idx" to table: "availability_log"
CREATE INDEX "availability_log_created_idx" ON "public"."availability_log" ("created_at");
