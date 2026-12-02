-- Create "verification_files" table: Web App'dan yuklangan hujjat rasmlari (siqilgan, har biri ~0.3 MB)
CREATE TABLE "public"."verification_files" (
  "id" uuid NOT NULL,
  "verification_id" uuid NOT NULL,
  "content_type" text NOT NULL,
  "data" bytea NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "verification_files_verification_id_fkey" FOREIGN KEY ("verification_id") REFERENCES "public"."verifications" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "verification_files_verification_idx" to table: "verification_files"
CREATE INDEX "verification_files_verification_idx" ON "public"."verification_files" ("verification_id");
