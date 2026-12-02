-- Create "referral_codes" table: har foydalanuvchining shaxsiy taklif kodi (t.me/<bot>?start=r_<code>)
CREATE TABLE "public"."referral_codes" (
  "profile_id" uuid NOT NULL,
  "code" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("profile_id"),
  CONSTRAINT "referral_codes_code_key" UNIQUE ("code"),
  CONSTRAINT "referral_codes_profile_id_fkey" FOREIGN KEY ("profile_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create "referrals" table: kim kimni olib kelgan (bir odamni faqat bir kishi taklif qilgan bo'ladi)
CREATE TABLE "public"."referrals" (
  "invitee_id" uuid NOT NULL,
  "inviter_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("invitee_id"),
  CONSTRAINT "referrals_invitee_id_fkey" FOREIGN KEY ("invitee_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "referrals_inviter_id_fkey" FOREIGN KEY ("inviter_id") REFERENCES "public"."profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "referrals_inviter_idx" to table: "referrals"
CREATE INDEX "referrals_inviter_idx" ON "public"."referrals" ("inviter_id");
