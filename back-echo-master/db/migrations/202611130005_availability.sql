-- Create "driver_availability" table: "Hozir bo'shman" — yo'nalishsiz bo'sh haydovchi (hudud + joylar + muddat)
CREATE TABLE "public"."driver_availability" (
  "profile_id" uuid NOT NULL,
  "region" text NOT NULL,
  "district" text NOT NULL DEFAULT '',
  "seats" integer NOT NULL,
  "until" timestamptz NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("profile_id"),
  CONSTRAINT "driver_availability_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "driver_availability_region_idx" to table: "driver_availability"
CREATE INDEX "driver_availability_region_idx" ON "public"."driver_availability" ("region", "until");
