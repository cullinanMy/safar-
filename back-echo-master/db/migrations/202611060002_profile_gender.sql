-- Modify "profiles" table: jinsi (ixtiyoriy) — e'londa ko'rinadi, qidiruvda filtr
ALTER TABLE "public"."profiles" ADD COLUMN "gender" text NOT NULL DEFAULT '', ADD CONSTRAINT "profiles_gender_check" CHECK (gender = ANY (ARRAY[''::text, 'male'::text, 'female'::text]));
