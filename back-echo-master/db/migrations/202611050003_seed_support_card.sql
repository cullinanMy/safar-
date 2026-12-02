-- Boshlang'ich "Loyihani qo'llab-quvvatlash" kartasi (admin paneldan o'zgartiriladi).
INSERT INTO "public"."app_settings" ("key", "value")
VALUES ('support_card', '{"enabled": true, "card_number": "9860170104899548", "holder": "", "bank": "", "note": ""}')
ON CONFLICT ("key") DO NOTHING;
