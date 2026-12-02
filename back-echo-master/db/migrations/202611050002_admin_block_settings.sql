-- Modify "profiles" table
ALTER TABLE "public"."profiles" ADD COLUMN "blocked_at" timestamptz NULL;
-- Create "app_settings" table
CREATE TABLE "public"."app_settings" (
  "key" text NOT NULL,
  "value" jsonb NOT NULL,
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("key")
);
