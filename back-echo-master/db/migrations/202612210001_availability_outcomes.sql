-- «Hozir böşman»: yölovçi böş haydovçiga qönğiroq qildi (bir juftlik — bir qator, oxirgi vaqti)
CREATE TABLE "availability_contacts" (
  "driver_id" uuid NOT NULL,
  "viewer_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("driver_id", "viewer_id"),
  CONSTRAINT "availability_contacts_driver_id_fkey" FOREIGN KEY ("driver_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "availability_contacts_viewer_id_fkey" FOREIGN KEY ("viewer_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- «Band böldim» bosilganda haydovçi nima degani: found_safar | found_other | busy
CREATE TABLE "availability_outcomes" (
  "id" bigserial NOT NULL,
  "profile_id" uuid NOT NULL,
  "region" text NOT NULL DEFAULT '',
  "outcome" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "availability_outcomes_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
CREATE INDEX "availability_outcomes_created_idx" ON "availability_outcomes" ("created_at");
