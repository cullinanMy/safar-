-- Create "support_messages" table: botga yozilgan xabarlar va admin javoblari (admin paneldagi "Xabarlar")
CREATE TABLE "public"."support_messages" (
  "id" bigserial NOT NULL,
  "telegram_id" bigint NOT NULL,
  "direction" text NOT NULL,
  "text" text NOT NULL,
  "admin_telegram_id" bigint NOT NULL DEFAULT 0,
  "read_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "support_messages_direction_check" CHECK (direction IN ('in', 'out'))
);
-- Create index "support_messages_chat_idx" to table: "support_messages"
CREATE INDEX "support_messages_chat_idx" ON "public"."support_messages" ("telegram_id", "created_at");
-- Create index "support_messages_unread_idx" to table: "support_messages"
CREATE INDEX "support_messages_unread_idx" ON "public"."support_messages" ("created_at") WHERE direction = 'in' AND read_at IS NULL;
