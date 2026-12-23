-- name: GetUserByEmail :one
SELECT id, email, display_name, password_hash, created_at, updated_at
FROM users
WHERE email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, display_name, password_hash, created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: CreateSession :one
INSERT INTO auth_sessions (
    id,
    user_id,
    token_hash,
    user_agent,
    ip_address,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, user_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at;

-- name: GetSessionByTokenHash :one
SELECT id, user_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at
FROM auth_sessions
WHERE token_hash = $1
LIMIT 1;

-- name: RevokeSession :exec
UPDATE auth_sessions
SET revoked_at = NOW()
WHERE id = $1;

-- name: GetProfileByTelegramID :one
SELECT * FROM profiles
WHERE telegram_id = $1
LIMIT 1;

-- name: GetProfileByID :one
SELECT * FROM profiles
WHERE id = $1
LIMIT 1;

-- name: UpsertProfileIdentity :one
-- Yangi foydalanuvchi darhol yo'lovchi bo'ladi (haydovchi profilda almashtiradi); mavjudlarning roli o'zgarmaydi
INSERT INTO profiles (
    id,
    telegram_id,
    first_name,
    last_name,
    username,
    language_code,
    role
) VALUES (
    $1, $2, $3, $4, $5, $6, 'passenger'
)
ON CONFLICT (telegram_id) DO UPDATE
-- Ilovada tahrirlangan ism saqlanadi
SET first_name = CASE WHEN profiles.name_locked THEN profiles.first_name ELSE EXCLUDED.first_name END,
    last_name = CASE WHEN profiles.name_locked THEN profiles.last_name ELSE EXCLUDED.last_name END,
    username = EXCLUDED.username,
    language_code = EXCLUDED.language_code,
    updated_at = NOW()
RETURNING *;

-- name: UpdateProfileDetails :one
UPDATE profiles
SET role = $2,
    phone = $3,
    car_model = $4,
    car_brand = $5,
    amenities = $6,
    gender = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateProfileName :one
UPDATE profiles
SET first_name = $2,
    last_name = '',
    name_locked = TRUE,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateOpenListingsPhone :exec
-- Telefon o'zgarsa, faol e'lonlarda ham yangisi ko'rinsin
UPDATE listings
SET phone = $2,
    updated_at = NOW()
WHERE owner_id = $1
  AND status = 'active';

-- name: CreateListing :one
INSERT INTO listings (
    id,
    owner_id,
    kind,
    from_region,
    from_place,
    to_region,
    to_place,
    departs_at,
    seats,
    price,
    comment,
    phone,
    amenities,
    from_district,
    to_district,
    parcel,
    car_brands,
    pickup_lat,
    pickup_lng,
    pickup_address
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
)
RETURNING *;

-- name: GetListingByID :one
SELECT sqlc.embed(l),
       p.first_name AS owner_first_name, p.username AS owner_username, p.car_model AS owner_car_model, p.car_brand AS owner_car_brand, p.telegram_id AS owner_telegram_id, p.language_code AS owner_language_code, p.gender AS owner_gender, p.verified AS owner_verified, p.licensed AS owner_licensed, p.avatar_id AS owner_avatar_id,
       (SELECT COALESCE(AVG(r.stars), 0) FROM ratings r WHERE r.to_profile_id = p.id)::float8 AS owner_rating,
       (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = p.id)::bigint AS owner_rating_count
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE l.id = $1
LIMIT 1;

-- name: ListActiveListings :many
SELECT sqlc.embed(l),
       p.first_name AS owner_first_name, p.username AS owner_username, p.car_model AS owner_car_model, p.car_brand AS owner_car_brand, p.telegram_id AS owner_telegram_id, p.language_code AS owner_language_code, p.gender AS owner_gender, p.verified AS owner_verified, p.licensed AS owner_licensed, p.avatar_id AS owner_avatar_id,
       (SELECT COALESCE(AVG(r.stars), 0) FROM ratings r WHERE r.to_profile_id = p.id)::float8 AS owner_rating,
       (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = p.id)::bigint AS owner_rating_count
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE l.kind = sqlc.arg('kind')
  AND l.status = 'active'
  AND l.departs_at >= sqlc.arg('departs_after')
  AND p.blocked_at IS NULL
  -- E'lon egasining hozirgi roli e'lon turiga mos (rolni almashtirgan odamning eski e'lonlari yashirinadi)
  AND p.role = CASE l.kind WHEN 'offer' THEN 'driver' ELSE 'passenger' END
  AND (sqlc.narg('from_region')::text IS NULL OR l.from_region = sqlc.narg('from_region'))
  AND (sqlc.narg('to_region')::text IS NULL OR l.to_region = sqlc.narg('to_region'))
  AND (sqlc.narg('departs_before')::timestamptz IS NULL OR l.departs_at < sqlc.narg('departs_before'))
  AND (cardinality(sqlc.arg('amenities')::text[]) = 0 OR l.amenities @> sqlc.arg('amenities')::text[])
  -- Tuman tanlansa: shu tuman yoki tumani ko'rsatilmagan (butun viloyat) e'lonlar
  AND (sqlc.arg('from_district')::text = '' OR l.from_district IN ('', sqlc.arg('from_district')::text))
  AND (sqlc.arg('to_district')::text = '' OR l.to_district IN ('', sqlc.arg('to_district')::text))
  -- Yo'lovchi tanlagan mashinalar: aniq model yoki butun marka (chevrolet = istalgan Chevrolet)
  AND (cardinality(sqlc.arg('car_brands')::text[]) = 0
       OR p.car_brand = ANY(sqlc.arg('car_brands')::text[])
       OR split_part(p.car_brand, '_', 1) = ANY(sqlc.arg('car_brands')::text[]))
  AND (sqlc.narg('parcel')::boolean IS NULL OR l.parcel = sqlc.narg('parcel')::boolean)
  -- Kun vaqti (Toshkent): masalan ertalab 05:00-12:00
  AND (sqlc.narg('time_from')::time IS NULL OR (l.departs_at AT TIME ZONE 'Asia/Tashkent')::time >= sqlc.narg('time_from')::time)
  AND (sqlc.narg('time_to')::time IS NULL OR (l.departs_at AT TIME ZONE 'Asia/Tashkent')::time < sqlc.narg('time_to')::time)
  -- E'lon egasining jinsi
  AND (sqlc.arg('gender')::text = '' OR p.gender = sqlc.arg('gender')::text)
  -- Faqat tasdiqlangan haydovchilar
  AND (NOT sqlc.arg('verified_only')::boolean OR p.verified)
ORDER BY l.departs_at ASC, l.created_at DESC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: CountActiveListings :one
SELECT COUNT(*)
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE l.kind = sqlc.arg('kind')
  AND l.status = 'active'
  AND l.departs_at >= sqlc.arg('departs_after')
  AND p.blocked_at IS NULL
  -- E'lon egasining hozirgi roli e'lon turiga mos (rolni almashtirgan odamning eski e'lonlari yashirinadi)
  AND p.role = CASE l.kind WHEN 'offer' THEN 'driver' ELSE 'passenger' END
  AND (sqlc.narg('from_region')::text IS NULL OR l.from_region = sqlc.narg('from_region'))
  AND (sqlc.narg('to_region')::text IS NULL OR l.to_region = sqlc.narg('to_region'))
  AND (sqlc.narg('departs_before')::timestamptz IS NULL OR l.departs_at < sqlc.narg('departs_before'))
  AND (cardinality(sqlc.arg('amenities')::text[]) = 0 OR l.amenities @> sqlc.arg('amenities')::text[])
  -- Tuman tanlansa: shu tuman yoki tumani ko'rsatilmagan (butun viloyat) e'lonlar
  AND (sqlc.arg('from_district')::text = '' OR l.from_district IN ('', sqlc.arg('from_district')::text))
  AND (sqlc.arg('to_district')::text = '' OR l.to_district IN ('', sqlc.arg('to_district')::text))
  -- Yo'lovchi tanlagan mashinalar: aniq model yoki butun marka (chevrolet = istalgan Chevrolet)
  AND (cardinality(sqlc.arg('car_brands')::text[]) = 0
       OR p.car_brand = ANY(sqlc.arg('car_brands')::text[])
       OR split_part(p.car_brand, '_', 1) = ANY(sqlc.arg('car_brands')::text[]))
  AND (sqlc.narg('parcel')::boolean IS NULL OR l.parcel = sqlc.narg('parcel')::boolean)
  -- Kun vaqti (Toshkent): masalan ertalab 05:00-12:00
  AND (sqlc.narg('time_from')::time IS NULL OR (l.departs_at AT TIME ZONE 'Asia/Tashkent')::time >= sqlc.narg('time_from')::time)
  AND (sqlc.narg('time_to')::time IS NULL OR (l.departs_at AT TIME ZONE 'Asia/Tashkent')::time < sqlc.narg('time_to')::time)
  -- E'lon egasining jinsi
  AND (sqlc.arg('gender')::text = '' OR p.gender = sqlc.arg('gender')::text)
  -- Faqat tasdiqlangan haydovchilar
  AND (NOT sqlc.arg('verified_only')::boolean OR p.verified);

-- name: ListListingsByOwner :many
SELECT sqlc.embed(l),
       p.first_name AS owner_first_name, p.username AS owner_username, p.car_model AS owner_car_model, p.car_brand AS owner_car_brand, p.telegram_id AS owner_telegram_id, p.language_code AS owner_language_code, p.gender AS owner_gender, p.verified AS owner_verified, p.licensed AS owner_licensed, p.avatar_id AS owner_avatar_id,
       (SELECT COALESCE(AVG(r.stars), 0) FROM ratings r WHERE r.to_profile_id = p.id)::float8 AS owner_rating,
       (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = p.id)::bigint AS owner_rating_count
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE l.owner_id = sqlc.arg('owner_id')
  -- Faqat hozirgi rolga mos e'lonlar ('' = hammasi)
  AND (sqlc.arg('kind')::text = '' OR l.kind = sqlc.arg('kind')::text)
ORDER BY l.created_at DESC
LIMIT 100;

-- name: CountOpenListingsByOwner :one
SELECT COUNT(*)
FROM listings
WHERE owner_id = $1
  AND status = 'active'
  AND departs_at >= $2;

-- name: CloseListing :execrows
UPDATE listings
SET status = 'closed',
    close_reason = $3,
    updated_at = NOW()
WHERE id = $1
  AND owner_id = $2
  AND status = 'active';

-- name: FindMatchingListings :many
-- Active listings of the opposite kind on the same route and time window.
-- min_seats/max_seats bound the other side's seats; must_have/within compare amenities.
SELECT sqlc.embed(l),
       p.first_name AS owner_first_name, p.username AS owner_username, p.car_model AS owner_car_model, p.car_brand AS owner_car_brand, p.telegram_id AS owner_telegram_id, p.language_code AS owner_language_code, p.gender AS owner_gender, p.verified AS owner_verified, p.licensed AS owner_licensed, p.avatar_id AS owner_avatar_id,
       (SELECT COALESCE(AVG(r.stars), 0) FROM ratings r WHERE r.to_profile_id = p.id)::float8 AS owner_rating,
       (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = p.id)::bigint AS owner_rating_count
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE l.kind = sqlc.arg('kind')
  AND l.status = 'active'
  AND l.from_region = sqlc.arg('from_region')
  AND l.to_region = sqlc.arg('to_region')
  AND l.departs_at BETWEEN sqlc.arg('departs_from') AND sqlc.arg('departs_to')
  AND l.owner_id <> sqlc.arg('exclude_owner')
  AND p.blocked_at IS NULL
  -- E'lon egasining hozirgi roli e'lon turiga mos (rolni almashtirgan odamning eski e'lonlari yashirinadi)
  AND p.role = CASE l.kind WHEN 'offer' THEN 'driver' ELSE 'passenger' END
  AND l.seats BETWEEN sqlc.arg('min_seats') AND sqlc.arg('max_seats')
  AND l.amenities @> sqlc.arg('must_have')::text[]
  AND (sqlc.narg('within')::text[] IS NULL OR l.amenities <@ sqlc.narg('within')::text[])
  -- Yangi buyurtma haydovchilarni qidirsa: haydovchi mashinasi buyurtmadagi ro'yxatda bo'lsin
  AND (cardinality(sqlc.arg('wanted_cars')::text[]) = 0
       OR p.car_brand = ANY(sqlc.arg('wanted_cars')::text[])
       OR split_part(p.car_brand, '_', 1) = ANY(sqlc.arg('wanted_cars')::text[]))
  -- Yangi safar buyurtmalarni qidirsa: buyurtma shu mashinani qabul qilsin
  AND (sqlc.narg('offer_car')::text IS NULL
       OR cardinality(l.car_brands) = 0
       OR sqlc.narg('offer_car')::text = ANY(l.car_brands)
       OR split_part(sqlc.narg('offer_car')::text, '_', 1) = ANY(l.car_brands))
ORDER BY l.departs_at ASC
LIMIT 50;

-- name: DeleteDemoProfiles :execrows
-- cmd/seed: demo foydalanuvchilar (Telegram ID 990000000..990999999) va ularning e'lonlari/fikrlari
DELETE FROM profiles
WHERE telegram_id BETWEEN 990000000 AND 990999999;

-- name: SetListingChannelMessage :exec
UPDATE listings
SET channel_message_id = $2
WHERE id = $1;

-- name: CreateSearchMiss :exec
-- Bir odamning bir xil qidiruvi 30 daqiqada bir marta yoziladi (sahifa har 20 soniyada yangilanadi — sanoq şişmasin)
INSERT INTO search_misses (profile_id, kind, from_region, to_region, from_district, to_district, date)
SELECT sqlc.narg('profile_id')::uuid, sqlc.arg('kind')::text, sqlc.arg('from_region')::text, sqlc.arg('to_region')::text,
       sqlc.arg('from_district')::text, sqlc.arg('to_district')::text, sqlc.narg('date')::date
WHERE NOT EXISTS (
    SELECT 1 FROM search_misses m
    WHERE m.profile_id IS NOT DISTINCT FROM sqlc.narg('profile_id')::uuid
      AND m.kind = sqlc.arg('kind')::text
      AND m.from_region = sqlc.arg('from_region')::text AND m.to_region = sqlc.arg('to_region')::text
      AND m.from_district = sqlc.arg('from_district')::text AND m.to_district = sqlc.arg('to_district')::text
      AND m.date IS NOT DISTINCT FROM sqlc.narg('date')::date
      AND m.created_at > NOW() - INTERVAL '30 minutes'
);

-- name: ListFollowupDue :many
-- Safari o'tgan, hali "Bo'ldimi?" so'ralmagan faol e'lonlar
SELECT l.id, l.owner_id, l.kind, l.from_region, l.to_region, l.departs_at,
       p.telegram_id AS owner_telegram_id, p.language_code AS owner_language_code
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE l.status = 'active'
  AND p.role = CASE l.kind WHEN 'offer' THEN 'driver' ELSE 'passenger' END
  AND l.followup_sent_at IS NULL
  AND l.departs_at < sqlc.arg('before')::timestamptz
  AND l.departs_at > sqlc.arg('not_older_than')::timestamptz
ORDER BY l.departs_at
LIMIT 50;

-- name: MarkFollowupSent :exec
UPDATE listings SET followup_sent_at = NOW() WHERE id = $1;

-- name: ExpireListings :many
-- Javob bo'lmagan eski e'lonlar o'zi yopiladi
UPDATE listings
SET status = 'closed', close_reason = 'expired', updated_at = NOW()
WHERE status = 'active' AND departs_at < sqlc.arg('before')::timestamptz
RETURNING id, channel_message_id;

-- name: CloseListingAs :execrows
-- Egasining o'zi bot orqali yopadi (callback) — egasi tekshiriladi
UPDATE listings
SET status = 'closed', close_reason = $3, updated_at = NOW()
WHERE id = $1 AND owner_id = $2 AND status = 'active';

-- name: UpsertContact :execrows
INSERT INTO contacts (listing_id, viewer_id) VALUES ($1, $2)
ON CONFLICT (listing_id, viewer_id) DO NOTHING;

-- name: UpsertListingView :exec
INSERT INTO listing_views (listing_id, viewer_id) VALUES ($1, $2)
ON CONFLICT (listing_id, viewer_id) DO UPDATE SET views = listing_views.views + 1, last_at = NOW();

-- name: ListTripCounterparts :many
-- E'lon egasi kim bilan bog'langan: u qo'ng'iroq qilganlar + unga qo'ng'iroq qilganlar (safar atrofidagi 3 kun)
SELECT DISTINCT ON (x.profile_id) x.profile_id, p.first_name, p.car_brand, p.car_model, p.role, x.at
FROM (
    SELECT l2.owner_id AS profile_id, c.created_at AS at
    FROM contacts c
    JOIN listings l2 ON l2.id = c.listing_id
    WHERE c.viewer_id = sqlc.arg('owner_id')
      AND l2.departs_at BETWEEN sqlc.arg('from_at')::timestamptz AND sqlc.arg('to_at')::timestamptz
    UNION ALL
    SELECT c.viewer_id, c.created_at
    FROM contacts c
    WHERE c.listing_id = sqlc.arg('listing_id')
) x
JOIN profiles p ON p.id = x.profile_id
WHERE x.profile_id <> sqlc.arg('owner_id') AND p.blocked_at IS NULL
ORDER BY x.profile_id, x.at DESC
LIMIT 10;

-- name: UpsertRating :one
INSERT INTO ratings (id, from_profile_id, to_profile_id, listing_id, stars, comment, tags)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (from_profile_id, listing_id) DO UPDATE
SET to_profile_id = EXCLUDED.to_profile_id, stars = EXCLUDED.stars, comment = EXCLUDED.comment, tags = EXCLUDED.tags, created_at = NOW()
RETURNING *;

-- name: GetProfileRating :one
SELECT COALESCE(AVG(stars), 0)::float8 AS avg, COUNT(*)::bigint AS total
FROM ratings WHERE to_profile_id = $1;

-- name: CreateReport :one
INSERT INTO reports (id, reporter_id, target_id, listing_id, reason, comment)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: CountOpenReportsBy :one
SELECT COUNT(*)::bigint FROM reports WHERE reporter_id = $1 AND created_at > NOW() - INTERVAL '1 day';

-- name: SetProfileVerified :one
UPDATE profiles SET verified = sqlc.arg('verified')::boolean,
  verified_at = CASE WHEN sqlc.arg('verified')::boolean THEN NOW() ELSE NULL END,
  licensed = CASE WHEN sqlc.arg('verified')::boolean THEN sqlc.arg('licensed')::boolean ELSE FALSE END,
  updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: GetOpenVerification :one
SELECT * FROM verifications WHERE profile_id = $1 AND status IN ('draft', 'pending') LIMIT 1;

-- name: GetLatestVerification :one
SELECT * FROM verifications WHERE profile_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: CreateVerification :one
INSERT INTO verifications (id, profile_id) VALUES ($1, $2) RETURNING *;

-- name: AddVerificationFile :one
UPDATE verifications SET file_ids = array_append(file_ids, sqlc.arg('file_id')::text)
WHERE id = $1 AND status = 'draft'
RETURNING *;

-- name: SubmitVerification :one
UPDATE verifications SET status = 'pending', submitted_at = NOW()
WHERE id = $1 AND status = 'draft'
RETURNING *;

-- name: CancelVerification :execrows
DELETE FROM verifications WHERE profile_id = $1 AND status = 'draft';

-- name: GetVerification :one
SELECT * FROM verifications WHERE id = $1 LIMIT 1;

-- name: ReviewVerification :one
UPDATE verifications SET status = sqlc.arg('status'), reject_reason = sqlc.arg('reject_reason'), reviewed_at = NOW(),
  photos_count = cardinality(file_ids)
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: ListSubscriptions :many
SELECT * FROM subscriptions WHERE profile_id = $1 ORDER BY created_at DESC;

-- name: CountSubscriptions :one
SELECT COUNT(*)::bigint FROM subscriptions WHERE profile_id = $1;

-- name: CreateSubscription :one
INSERT INTO subscriptions (id, profile_id, kind, from_region, to_region, from_district, to_district)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (profile_id, kind, from_region, to_region) DO UPDATE SET from_district = EXCLUDED.from_district, to_district = EXCLUDED.to_district
RETURNING *;

-- name: DeleteSubscription :execrows
DELETE FROM subscriptions WHERE id = $1 AND profile_id = $2;

-- name: ListSubscribers :many
SELECT p.telegram_id, p.language_code, p.id AS profile_id
FROM subscriptions s
JOIN profiles p ON p.id = s.profile_id
WHERE s.kind = $1 AND s.from_region = $2 AND s.to_region = $3
  AND p.id <> sqlc.arg('exclude_owner') AND p.blocked_at IS NULL AND p.telegram_id <> 0
  -- obuna faqat joriy rolga mos bo'lsa ishlaydi: haydovchi buyurtmalarni, yo'lovchi safarlarni kuzatadi
  AND s.kind = CASE p.role WHEN 'driver' THEN 'request' ELSE 'offer' END
LIMIT 100;

-- name: CreateNotification :one
INSERT INTO notifications (id, profile_id, kind, title, body, url)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListNotifications :many
SELECT * FROM notifications WHERE profile_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountUnreadNotifications :one
SELECT COUNT(*)::bigint FROM notifications WHERE profile_id = $1 AND read_at IS NULL;

-- name: MarkNotificationRead :execrows
UPDATE notifications SET read_at = NOW() WHERE id = $1 AND profile_id = $2 AND read_at IS NULL;

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications SET read_at = NOW() WHERE profile_id = $1 AND read_at IS NULL;

-- name: DeleteOldNotifications :execrows
DELETE FROM notifications WHERE created_at < NOW() - INTERVAL '60 days';

-- name: CreateVerificationFile :exec
INSERT INTO verification_files (id, verification_id, content_type, data, encrypted) VALUES ($1, $2, $3, $4, $5);

-- name: GetVerificationFile :one
SELECT content_type, data, encrypted FROM verification_files WHERE id = $1 LIMIT 1;

-- name: PurgeVerificationFiles :execrows
-- Qaror chiqqach: rasmlar o'chadi, soni qoladi (admin ro'yxati uchun)
WITH gone AS (DELETE FROM verification_files vf WHERE vf.verification_id = sqlc.arg('verification_id')::uuid RETURNING 1)
UPDATE verifications v SET photos_count = cardinality(v.file_ids), file_ids = '{}' WHERE v.id = sqlc.arg('verification_id')::uuid;

-- name: DeleteStaleDrafts :execrows
-- 14 kundan beri yuborilmagan qoralamalar (rasmlari CASCADE bilan ketadi)
DELETE FROM verifications WHERE status = 'draft' AND created_at < NOW() - INTERVAL '14 days';

-- name: DeleteVerificationFile :exec
DELETE FROM verification_files WHERE id = $1;

-- name: RemoveVerificationFileRef :one
UPDATE verifications SET file_ids = array_remove(file_ids, sqlc.arg('file_id')::text)
WHERE id = $1 AND status = 'draft'
RETURNING *;

-- name: GetReferralCode :one
SELECT code FROM referral_codes WHERE profile_id = $1;

-- name: CreateReferralCode :exec
INSERT INTO referral_codes (profile_id, code) VALUES ($1, $2)
ON CONFLICT (profile_id) DO NOTHING;

-- name: ReferralInviterByCode :one
SELECT profile_id FROM referral_codes WHERE code = $1;

-- name: CreateReferral :execrows
INSERT INTO referrals (invitee_id, inviter_id) VALUES ($1, $2)
ON CONFLICT (invitee_id) DO NOTHING;

-- name: CountReferrals :one
SELECT COUNT(*)::bigint FROM referrals WHERE inviter_id = $1;

-- name: CreateRecurringTrip :one
INSERT INTO recurring_trips (
  id, owner_id, kind, from_region, from_district, from_place, to_region, to_district, to_place,
  depart_time, weekdays, seats, price, comment, amenities, parcel, car_brands, pickup_lat, pickup_lng, pickup_address
) VALUES (
  sqlc.arg('id'), sqlc.arg('owner_id'), sqlc.arg('kind'), sqlc.arg('from_region'), sqlc.arg('from_district'), sqlc.arg('from_place'),
  sqlc.arg('to_region'), sqlc.arg('to_district'), sqlc.arg('to_place'), sqlc.arg('depart_time'), sqlc.arg('weekdays'),
  sqlc.arg('seats'), sqlc.arg('price'), sqlc.arg('comment'), sqlc.arg('amenities'), sqlc.arg('parcel'), sqlc.arg('car_brands'),
  sqlc.narg('pickup_lat'), sqlc.narg('pickup_lng'), sqlc.arg('pickup_address')
)
RETURNING *;

-- name: ListRecurringTripsByOwner :many
SELECT * FROM recurring_trips WHERE owner_id = $1 ORDER BY created_at;

-- name: GetRecurringTrip :one
SELECT * FROM recurring_trips WHERE id = $1;

-- name: CountRecurringTripsByOwner :one
SELECT COUNT(*)::bigint FROM recurring_trips WHERE owner_id = $1;

-- name: SetRecurringTripActive :one
UPDATE recurring_trips SET active = sqlc.arg('active'), updated_at = now()
WHERE id = sqlc.arg('id') AND owner_id = sqlc.arg('owner_id')
RETURNING *;

-- name: DeleteRecurringTrip :execrows
DELETE FROM recurring_trips WHERE id = $1 AND owner_id = $2;

-- name: RecurringTripsToAsk :many
-- Ertangi kun hafta kuniga to'g'ri keladigan, hali so'ralmagan faol reyslar (egasi shu rolda bo'lsa)
SELECT r.id, p.telegram_id, p.language_code
FROM recurring_trips r
JOIN profiles p ON p.id = r.owner_id
WHERE r.active
  AND (r.weekdays & sqlc.arg('weekday_bit')::smallint) <> 0
  AND (r.asked_for IS NULL OR r.asked_for < sqlc.arg('trip_date')::date)
  AND p.blocked_at IS NULL AND p.telegram_id <> 0
  AND p.role = CASE r.kind WHEN 'offer' THEN 'driver' ELSE 'passenger' END
LIMIT 500;

-- name: MarkRecurringTripAsked :execrows
-- Shartli: bir nechta API nusxasi bo'lsa ham faqat bittasi so'raydi
UPDATE recurring_trips SET asked_for = sqlc.arg('trip_date')::date
WHERE id = sqlc.arg('id') AND (asked_for IS NULL OR asked_for < sqlc.arg('trip_date')::date);

-- name: ConfirmRecurringTrip :execrows
UPDATE recurring_trips SET confirmed_for = asked_for, updated_at = now()
WHERE id = sqlc.arg('id') AND owner_id = sqlc.arg('owner_id') AND active
  AND asked_for = sqlc.arg('trip_date')::date
  AND (confirmed_for IS NULL OR confirmed_for < asked_for);

-- name: RecurringTripsToPost :many
SELECT * FROM recurring_trips
WHERE confirmed_for IS NOT NULL AND (posted_for IS NULL OR posted_for < confirmed_for)
LIMIT 200;

-- name: MarkRecurringTripPosted :execrows
-- Shartli: e'lon ikki marta joylanmasin
UPDATE recurring_trips SET posted_for = sqlc.arg('trip_date')::date
WHERE id = sqlc.arg('id') AND (posted_for IS NULL OR posted_for < sqlc.arg('trip_date')::date);

-- name: CreatePhoto :one
INSERT INTO photos (id, profile_id, kind, content_type, size) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetPhoto :one
SELECT * FROM photos WHERE id = $1;

-- name: ListPhotosByProfile :many
SELECT * FROM photos WHERE profile_id = $1 ORDER BY kind, created_at;

-- name: CountPhotosByKind :one
SELECT COUNT(*)::bigint FROM photos WHERE profile_id = $1 AND kind = $2;

-- name: DeletePhoto :execrows
DELETE FROM photos WHERE id = $1 AND profile_id = $2;

-- name: DeletePhotosByProfile :many
DELETE FROM photos WHERE profile_id = $1 RETURNING id;

-- name: SetProfileAvatar :exec
UPDATE profiles SET avatar_id = sqlc.narg('avatar_id'), updated_at = now() WHERE id = sqlc.arg('id');

-- name: ProfileRatingTags :many
-- Haydovchi/yo'lovchi sahifasi: har bir belgi necha marta tanlangan
SELECT t.tag::text AS tag, COUNT(*)::bigint AS total
FROM ratings r, unnest(r.tags) AS t(tag)
WHERE r.to_profile_id = $1
GROUP BY t.tag
ORDER BY total DESC, tag;

-- name: GetPublicProfile :one
SELECT sqlc.embed(p),
       (SELECT COALESCE(AVG(r.stars), 0)::float8 FROM ratings r WHERE r.to_profile_id = p.id) AS rating,
       (SELECT COUNT(*)::bigint FROM ratings r WHERE r.to_profile_id = p.id) AS rating_count,
       (SELECT COUNT(*)::bigint FROM listings l WHERE l.owner_id = p.id AND l.close_reason = 'found_safar') AS trips
FROM profiles p
WHERE p.id = $1;

-- name: UpsertAvailability :one
INSERT INTO driver_availability (profile_id, region, district, seats, until)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (profile_id) DO UPDATE SET region = EXCLUDED.region, district = EXCLUDED.district, seats = EXCLUDED.seats, until = EXCLUDED.until, created_at = now()
RETURNING *;

-- name: GetAvailability :one
SELECT * FROM driver_availability WHERE profile_id = $1;

-- name: DeleteAvailability :execrows
DELETE FROM driver_availability WHERE profile_id = $1;

-- name: ListAvailableDrivers :many
-- Yo'lovchi qidiruvi: shu viloyatda hozir bo'sh haydovchilar (bloklanmagan, haydovchi rolida)
SELECT a.*, p.first_name, p.phone, p.username, p.car_brand, p.car_model, p.gender, p.verified, p.avatar_id,
       (SELECT COALESCE(AVG(r.stars), 0)::float8 FROM ratings r WHERE r.to_profile_id = p.id) AS rating,
       (SELECT COUNT(*)::bigint FROM ratings r WHERE r.to_profile_id = p.id) AS rating_count
FROM driver_availability a
JOIN profiles p ON p.id = a.profile_id
WHERE a.region = sqlc.arg('region') AND a.until > sqlc.arg('now')::timestamptz
  AND p.role = 'driver' AND p.blocked_at IS NULL AND p.id <> sqlc.arg('viewer')
ORDER BY p.verified DESC, rating_count DESC, a.created_at DESC
LIMIT 20;

-- name: AvailableDriversToNotify :many
-- Yangi buyurtma chiqdi: shu viloyatda bo'sh turgan haydovchilarga xabar
SELECT p.id, p.telegram_id, p.language_code
FROM driver_availability a
JOIN profiles p ON p.id = a.profile_id
WHERE a.region = sqlc.arg('region') AND a.until > sqlc.arg('now')::timestamptz
  AND p.role = 'driver' AND p.blocked_at IS NULL AND p.telegram_id <> 0 AND p.id <> sqlc.arg('owner_id')
LIMIT 200;

-- name: DeleteExpiredAvailability :execrows
DELETE FROM driver_availability WHERE until < sqlc.arg('before')::timestamptz;

-- name: CreateListingShare :exec
INSERT INTO listing_shares (listing_id, profile_id) VALUES ($1, $2);

-- name: LogAvailability :exec
INSERT INTO availability_log (profile_id, region, hours) VALUES ($1, $2, $3);

-- name: UpsertAvailabilityContact :exec
INSERT INTO availability_contacts (driver_id, viewer_id) VALUES ($1, $2)
ON CONFLICT (driver_id, viewer_id) DO UPDATE SET created_at = NOW();

-- name: LogAvailabilityOutcome :exec
INSERT INTO availability_outcomes (profile_id, region, outcome) VALUES ($1, $2, $3);

-- name: AvailabilityCounterparts :many
-- Böş haydovçiga oxirgi vaqtda qönğiroq qilgan yölovçilar («Kim bilan ketdingiz?»)
SELECT c.viewer_id AS profile_id, p.first_name, p.car_brand, p.car_model, p.role
FROM availability_contacts c
JOIN profiles p ON p.id = c.viewer_id
WHERE c.driver_id = sqlc.arg('driver_id') AND c.created_at >= sqlc.arg('since')::timestamptz AND p.blocked_at IS NULL
ORDER BY c.created_at DESC
LIMIT 10;

-- name: AvailabilityRelated :one
-- Ikki odam «Hozir böşman» orqali boğlanganmi (qaysi biri haydovçi bölişidan qat'i nazar)
SELECT EXISTS (
    SELECT 1 FROM availability_contacts c
    WHERE ((c.driver_id = sqlc.arg('a') AND c.viewer_id = sqlc.arg('b')) OR (c.driver_id = sqlc.arg('b') AND c.viewer_id = sqlc.arg('a')))
      AND c.created_at >= sqlc.arg('since')::timestamptz
)::boolean AS related;

-- name: RatedWithoutListingSince :one
SELECT EXISTS (
    SELECT 1 FROM ratings r
    WHERE r.from_profile_id = $1 AND r.to_profile_id = $2 AND r.listing_id IS NULL AND r.created_at >= sqlc.arg('since')::timestamptz
)::boolean AS rated;

-- name: MarkTutorialSent :execrows
-- 1 — yangi (yuborish kerak), 0 — oldin yuborilgan
INSERT INTO tutorial_sent (profile_id, name) VALUES ($1, $2)
ON CONFLICT (profile_id, name) DO NOTHING;

-- name: UnmarkTutorialSent :exec
-- Yuborib bölmasa — keyingi safar qayta urinish uçun
DELETE FROM tutorial_sent WHERE profile_id = $1 AND name = $2;
