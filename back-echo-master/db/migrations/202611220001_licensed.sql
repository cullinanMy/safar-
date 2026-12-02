-- Modify "profiles" table: taksi litsenziyasi (admin tasdiqlashda belgilaydi)
ALTER TABLE "public"."profiles" ADD COLUMN "licensed" boolean NOT NULL DEFAULT false;
