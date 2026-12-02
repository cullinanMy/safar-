-- Modify "profiles" table: admin tasdiqlagan haydovchi (hujjatlar bot orqali yuboriladi)
ALTER TABLE "public"."profiles" ADD COLUMN "verified" boolean NOT NULL DEFAULT false, ADD COLUMN "verified_at" timestamptz NULL;
-- Create "verifications" table: haydovchining hujjat rasmlari (Telegram file_id) va admin qarori
CREATE TABLE "public"."verifications" (
  "id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "status" text NOT NULL DEFAULT 'draft',
  "file_ids" text[] NOT NULL DEFAULT '{}',
  "reject_reason" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "submitted_at" timestamptz NULL,
  "reviewed_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "verifications_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "verifications_status_check" CHECK (status IN ('draft', 'pending', 'approved', 'rejected'))
);
-- Create index "verifications_one_open_idx": bitta foydalanuvchida bittadan ortiq ochiq so'rov bo'lmaydi
CREATE UNIQUE INDEX "verifications_one_open_idx" ON "public"."verifications" ("profile_id") WHERE status IN ('draft', 'pending');
-- Create index "verifications_status_idx" to table: "verifications"
CREATE INDEX "verifications_status_idx" ON "public"."verifications" ("status", "submitted_at" DESC);
-- Create "subscriptions" table: yo'nalishga obuna — yangi e'lon chiqsa bot xabar beradi
CREATE TABLE "public"."subscriptions" (
  "id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "from_region" text NOT NULL,
  "to_region" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "subscriptions_unique_key" UNIQUE ("profile_id", "kind", "from_region", "to_region"),
  CONSTRAINT "subscriptions_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "subscriptions_kind_check" CHECK (kind IN ('offer', 'request'))
);
-- Create index "subscriptions_route_idx" to table: "subscriptions"
CREATE INDEX "subscriptions_route_idx" ON "public"."subscriptions" ("kind", "from_region", "to_region");
