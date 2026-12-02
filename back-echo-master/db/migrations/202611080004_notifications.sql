-- Create "notifications" table: ilova ichidagi qo'ng'iroqcha (bot xabarlarining nusxasi)
CREATE TABLE "public"."notifications" (
  "id" uuid NOT NULL,
  "profile_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "title" text NOT NULL,
  "body" text NOT NULL DEFAULT '',
  "url" text NOT NULL DEFAULT '',
  "read_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "notifications_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "notifications_profile_idx" to table: "notifications"
CREATE INDEX "notifications_profile_idx" ON "public"."notifications" ("profile_id", "created_at" DESC);
-- Create index "notifications_unread_idx": o'qilmaganlar sonini tez hisoblash
CREATE INDEX "notifications_unread_idx" ON "public"."notifications" ("profile_id") WHERE read_at IS NULL;
