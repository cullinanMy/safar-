-- Qöllanma videolari: rol tanlanganda mos video bir marta yuboriladi (qayta yuborilmasin)
CREATE TABLE "tutorial_sent" (
  "profile_id" uuid NOT NULL,
  "name" text NOT NULL,
  "sent_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("profile_id", "name"),
  CONSTRAINT "tutorial_sent_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
