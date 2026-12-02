-- Modify "ratings" table: erkin matn o'rniga tayyor belgilar (maqtov / e'tiroz)
ALTER TABLE "public"."ratings" ADD COLUMN "tags" text[] NOT NULL DEFAULT '{}';
