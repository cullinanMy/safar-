-- Kim qaysi eʼlonni oçib körgan (admin panel: «Körganlar»). Bir odam — bir qator: birinçi/oxirgi marta va necha marta.
-- Egasi va adminlar yozilmaydi.
CREATE TABLE "listing_views" (
  "listing_id" uuid NOT NULL,
  "viewer_id" uuid NOT NULL,
  "first_at" timestamptz NOT NULL DEFAULT now(),
  "last_at" timestamptz NOT NULL DEFAULT now(),
  "views" integer NOT NULL DEFAULT 1,
  PRIMARY KEY ("listing_id", "viewer_id"),
  CONSTRAINT "listing_views_listing_id_fkey" FOREIGN KEY ("listing_id") REFERENCES "listings" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "listing_views_viewer_id_fkey" FOREIGN KEY ("viewer_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Admin: eʼlon boʻyiça bogʻlanganlar (contacts faqat viewer_id boʻyiça indekslangan edi)
CREATE INDEX IF NOT EXISTS "contacts_listing_idx" ON "contacts" ("listing_id", "created_at" DESC);
