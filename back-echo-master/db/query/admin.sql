-- Admin panel so'rovlari. Faqat /v1/admin (ADMIN_TELEGRAM_IDS) orqali ishlatiladi.

-- name: AdminStats :one
SELECT
    (SELECT COUNT(*) FROM profiles p1)::bigint AS users_total,
    (SELECT COUNT(*) FROM profiles p2 WHERE p2.role = 'driver')::bigint AS drivers,
    (SELECT COUNT(*) FROM profiles p3 WHERE p3.role = 'passenger')::bigint AS passengers,
    (SELECT COUNT(*) FROM profiles p4 WHERE p4.created_at >= sqlc.arg('since')::timestamptz)::bigint AS users_new,
    (SELECT COUNT(*) FROM profiles p5 WHERE p5.blocked_at IS NOT NULL)::bigint AS users_blocked,
    (SELECT COUNT(*) FROM listings l1)::bigint AS listings_total,
    (SELECT COUNT(*) FROM listings l2 WHERE l2.kind = 'offer' AND l2.status = 'active' AND l2.departs_at >= sqlc.arg('departs_after')::timestamptz)::bigint AS offers_active,
    (SELECT COUNT(*) FROM listings l3 WHERE l3.kind = 'request' AND l3.status = 'active' AND l3.departs_at >= sqlc.arg('departs_after')::timestamptz)::bigint AS requests_active,
    (SELECT COUNT(*) FROM listings l4 WHERE l4.created_at >= sqlc.arg('since')::timestamptz)::bigint AS listings_new,
    (SELECT COUNT(*) FROM listings l5 WHERE l5.close_reason = 'found_safar')::bigint AS found_via_safar,
    (SELECT COUNT(*) FROM feedback f1)::bigint AS feedback_total,
    (SELECT COALESCE(AVG(f2.rating), 0) FROM feedback f2)::float8 AS rating_avg,
    (SELECT COUNT(*) FROM reports r1 WHERE r1.status = 'open')::bigint AS reports_open,
    (SELECT COUNT(*) FROM verifications v1 WHERE v1.status = 'pending')::bigint AS verifications_pending;

-- name: AdminTopRoutes :many
SELECT from_region, to_region, COUNT(*)::bigint AS total
FROM listings
WHERE created_at >= sqlc.arg('since')
GROUP BY from_region, to_region
ORDER BY total DESC, from_region, to_region
LIMIT 5;

-- name: AdminListProfiles :many
SELECT sqlc.embed(p),
       (SELECT COUNT(*) FROM listings l WHERE l.owner_id = p.id)::bigint AS listings_count
FROM profiles p
WHERE (sqlc.arg('role')::text = '' OR p.role = sqlc.arg('role')::text)
  AND (NOT sqlc.arg('only_blocked')::boolean OR p.blocked_at IS NOT NULL)
  AND (sqlc.arg('search')::text = ''
       OR p.first_name ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.last_name ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.username ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.phone LIKE '%' || sqlc.arg('search')::text || '%'
       OR p.telegram_id::text = sqlc.arg('search')::text)
ORDER BY p.created_at DESC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: AdminCountProfiles :one
SELECT COUNT(*)::bigint
FROM profiles p
WHERE (sqlc.arg('role')::text = '' OR p.role = sqlc.arg('role')::text)
  AND (NOT sqlc.arg('only_blocked')::boolean OR p.blocked_at IS NOT NULL)
  AND (sqlc.arg('search')::text = ''
       OR p.first_name ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.last_name ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.username ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.phone LIKE '%' || sqlc.arg('search')::text || '%'
       OR p.telegram_id::text = sqlc.arg('search')::text);

-- name: SetProfileBlocked :one
UPDATE profiles
SET blocked_at = CASE WHEN sqlc.arg('blocked')::boolean THEN COALESCE(blocked_at, NOW()) ELSE NULL END,
    blocked_reason = CASE WHEN sqlc.arg('blocked')::boolean THEN sqlc.arg('reason')::text ELSE '' END,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: AdminListListings :many
SELECT sqlc.embed(l),
       p.first_name AS owner_first_name, p.username AS owner_username, p.car_model AS owner_car_model, p.car_brand AS owner_car_brand, p.telegram_id AS owner_telegram_id, p.language_code AS owner_language_code, p.gender AS owner_gender, p.verified AS owner_verified, p.licensed AS owner_licensed,
       (SELECT COALESCE(AVG(r.stars), 0) FROM ratings r WHERE r.to_profile_id = p.id)::float8 AS owner_rating,
       (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = p.id)::bigint AS owner_rating_count,
       (p.blocked_at IS NOT NULL)::boolean AS owner_blocked
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE (sqlc.arg('kind')::text = '' OR l.kind = sqlc.arg('kind')::text)
  -- status: active | closed | closed:<close_reason> (found_safar, found_other, cancelled, expired, admin)
  AND (sqlc.arg('status')::text = '' OR l.status = sqlc.arg('status')::text OR 'closed:' || l.close_reason = sqlc.arg('status')::text)
  AND (sqlc.arg('search')::text = ''
       OR l.phone LIKE '%' || sqlc.arg('search')::text || '%'
       OR p.first_name ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.username ILIKE '%' || sqlc.arg('search')::text || '%')
  AND (sqlc.arg('day_from')::timestamptz = '1970-01-01'::timestamptz
       OR (l.departs_at >= sqlc.arg('day_from')::timestamptz AND l.departs_at < sqlc.arg('day_to')::timestamptz))
ORDER BY CASE WHEN sqlc.arg('day_from')::timestamptz = '1970-01-01'::timestamptz THEN l.created_at ELSE l.departs_at END DESC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: AdminCountListings :one
SELECT COUNT(*)::bigint
FROM listings l
JOIN profiles p ON p.id = l.owner_id
WHERE (sqlc.arg('kind')::text = '' OR l.kind = sqlc.arg('kind')::text)
  -- status: active | closed | closed:<close_reason> (found_safar, found_other, cancelled, expired, admin)
  AND (sqlc.arg('status')::text = '' OR l.status = sqlc.arg('status')::text OR 'closed:' || l.close_reason = sqlc.arg('status')::text)
  AND (sqlc.arg('search')::text = ''
       OR l.phone LIKE '%' || sqlc.arg('search')::text || '%'
       OR p.first_name ILIKE '%' || sqlc.arg('search')::text || '%'
       OR p.username ILIKE '%' || sqlc.arg('search')::text || '%')
  AND (sqlc.arg('day_from')::timestamptz = '1970-01-01'::timestamptz
       OR (l.departs_at >= sqlc.arg('day_from')::timestamptz AND l.departs_at < sqlc.arg('day_to')::timestamptz))
;

-- name: AdminCloseListing :execrows
UPDATE listings
SET status = 'closed',
    close_reason = 'admin',
    updated_at = NOW()
WHERE id = $1
  AND status = 'active';

-- name: GetSetting :one
SELECT value FROM app_settings WHERE key = $1;

-- name: UpsertSetting :exec
INSERT INTO app_settings (key, value, updated_at)
VALUES ($1, $2, NOW())
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();

-- name: ListBroadcastRecipients :many
SELECT id, telegram_id, language_code
FROM profiles
WHERE blocked_at IS NULL
  AND (sqlc.arg('role')::text = '' OR role = sqlc.arg('role')::text)
ORDER BY created_at;

-- name: CreateFeedback :one
INSERT INTO feedback (id, profile_id, listing_id, rating, comment)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: AdminListFeedback :many
SELECT sqlc.embed(f),
       p.first_name AS author_first_name, p.username AS author_username, p.telegram_id AS author_telegram_id, p.role AS author_role
FROM feedback f
JOIN profiles p ON p.id = f.profile_id
WHERE (sqlc.arg('rating')::int = 0 OR f.rating = sqlc.arg('rating')::int)
ORDER BY f.created_at DESC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: AdminCountFeedback :one
SELECT COUNT(*)::bigint
FROM feedback f
WHERE (sqlc.arg('rating')::int = 0 OR f.rating = sqlc.arg('rating')::int);

-- name: AdminSearchMisses :many
-- Oxirgi N kundagi natijasiz qidiruvlar yo'nalish bo'yicha
-- Tuman bilan: "Navoiy, Karmana → Navoiy, Uçquduq" ("" — butun viloyat)
SELECT kind, from_region, from_district, to_region, to_district,
       COUNT(*)::bigint AS searches,
       COUNT(DISTINCT profile_id)::bigint AS people,
       MAX(created_at)::timestamptz AS last_at,
       (SELECT COUNT(*) FROM search_misses m2
         WHERE m2.kind = m.kind AND m2.from_region = m.from_region AND m2.to_region = m.to_region
           AND m2.from_district = m.from_district AND m2.to_district = m.to_district
           AND m2.date IS NOT NULL AND m2.date >= CURRENT_DATE)::bigint AS upcoming
FROM search_misses m
WHERE created_at >= sqlc.arg('since')::timestamptz
GROUP BY kind, from_region, from_district, to_region, to_district
ORDER BY searches DESC, last_at DESC
LIMIT 100;

-- name: AdminListReports :many
SELECT sqlc.embed(r),
       rp.first_name AS reporter_name, rp.telegram_id AS reporter_telegram_id,
       tp.first_name AS target_name, tp.username AS target_username, tp.telegram_id AS target_telegram_id,
       tp.phone AS target_phone, tp.role AS target_role, (tp.blocked_at IS NOT NULL)::boolean AS target_blocked,
       (SELECT COUNT(*) FROM reports r2 WHERE r2.target_id = r.target_id)::bigint AS target_reports
FROM reports r
JOIN profiles rp ON rp.id = r.reporter_id
JOIN profiles tp ON tp.id = r.target_id
WHERE (sqlc.arg('status')::text = '' OR r.status = sqlc.arg('status')::text)
ORDER BY (r.status = 'open') DESC, r.created_at DESC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: AdminCountReports :one
SELECT COUNT(*)::bigint FROM reports r
WHERE (sqlc.arg('status')::text = '' OR r.status = sqlc.arg('status')::text);

-- name: AdminResolveReport :execrows
UPDATE reports SET status = 'resolved', resolved_at = NOW() WHERE id = $1 AND status = 'open';

-- name: AdminOpenReportsCount :one
SELECT COUNT(*)::bigint FROM reports WHERE status = 'open';

-- name: AdminListVerifications :many
SELECT v.*, p.first_name, p.last_name, p.username, p.telegram_id, p.phone, p.car_brand, p.car_model, p.verified, p.licensed
FROM verifications v
JOIN profiles p ON p.id = v.profile_id
WHERE v.status = $1
ORDER BY v.submitted_at DESC NULLS LAST, v.created_at DESC
LIMIT $2 OFFSET $3;

-- name: AdminCountVerifications :one
SELECT COUNT(*)::bigint FROM verifications WHERE status = $1;

-- name: AdminDaily :one
SELECT
    (SELECT COUNT(*) FROM profiles p1 WHERE p1.created_at >= sqlc.arg('from_at')::timestamptz AND p1.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS users_new,
    (SELECT COUNT(*) FROM profiles p2 WHERE p2.role = 'driver' AND p2.created_at >= sqlc.arg('from_at')::timestamptz AND p2.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS drivers_new,
    (SELECT COUNT(*) FROM profiles p3 WHERE p3.role = 'passenger' AND p3.created_at >= sqlc.arg('from_at')::timestamptz AND p3.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS passengers_new,
    (SELECT COUNT(*) FROM listings l1 WHERE l1.kind = 'offer' AND l1.created_at >= sqlc.arg('from_at')::timestamptz AND l1.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS offers_new,
    (SELECT COUNT(*) FROM listings l2 WHERE l2.kind = 'request' AND l2.created_at >= sqlc.arg('from_at')::timestamptz AND l2.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS requests_new,
    (SELECT COUNT(*) FROM contacts c1 WHERE c1.created_at >= sqlc.arg('from_at')::timestamptz AND c1.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS contacts,
    (SELECT COUNT(*) FROM listings l3 WHERE l3.close_reason = 'found_safar' AND l3.updated_at >= sqlc.arg('from_at')::timestamptz AND l3.updated_at < sqlc.arg('to_at')::timestamptz)::bigint AS found_via_safar,
    (SELECT COUNT(*) FROM ratings r1 WHERE r1.created_at >= sqlc.arg('from_at')::timestamptz AND r1.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS ratings,
    (SELECT COUNT(*) FROM search_misses m1 WHERE m1.created_at >= sqlc.arg('from_at')::timestamptz AND m1.created_at < sqlc.arg('to_at')::timestamptz)::bigint AS misses,
    (SELECT COUNT(*) FROM profiles p4)::bigint AS users_total,
    (SELECT COUNT(*) FROM profiles p5 WHERE p5.role = 'driver')::bigint AS drivers,
    (SELECT COUNT(*) FROM profiles p6 WHERE p6.role = 'passenger')::bigint AS passengers,
    (SELECT COUNT(*) FROM listings l4 WHERE l4.kind = 'offer' AND l4.status = 'active' AND l4.departs_at >= sqlc.arg('departs_after')::timestamptz)::bigint AS offers_active,
    (SELECT COUNT(*) FROM listings l5 WHERE l5.kind = 'request' AND l5.status = 'active' AND l5.departs_at >= sqlc.arg('departs_after')::timestamptz)::bigint AS requests_active,
    (SELECT COUNT(*) FROM verifications v1 WHERE v1.status = 'pending')::bigint AS verifications_pending,
    (SELECT COUNT(*) FROM reports x1 WHERE x1.status = 'open')::bigint AS reports_open;

-- name: AdminTopInviters :many
SELECT p.id, p.first_name, p.last_name, p.username, p.role, COUNT(*)::bigint AS invited
FROM referrals r
JOIN profiles p ON p.id = r.inviter_id
GROUP BY p.id
ORDER BY invited DESC, p.first_name
LIMIT sqlc.arg('row_limit');

-- name: AdminNoShows :many
-- So'nggi kunlarda "Kelmadi" e'tirozi bir necha marta tushganlar
SELECT p.id, p.first_name, p.last_name, p.username, p.role, COUNT(*)::bigint AS total
FROM ratings r
JOIN profiles p ON p.id = r.to_profile_id
WHERE 'no_show' = ANY(r.tags) AND r.created_at >= sqlc.arg('since')::timestamptz
GROUP BY p.id
HAVING COUNT(*) >= sqlc.arg('min_count')::bigint
ORDER BY total DESC
LIMIT 20;

-- name: AdminShareStats :one
SELECT
    (SELECT COUNT(*) FROM listing_shares)::bigint AS total,
    (SELECT COUNT(*) FROM listing_shares s1 WHERE s1.created_at >= sqlc.arg('since')::timestamptz)::bigint AS recent,
    (SELECT COUNT(DISTINCT s2.profile_id) FROM listing_shares s2)::bigint AS sharers;

-- name: AdminTopSharedListings :many
SELECT l.id, l.kind, l.from_region, l.to_region, p.first_name, p.username, COUNT(*)::bigint AS shares
FROM listing_shares s
JOIN listings l ON l.id = s.listing_id
JOIN profiles p ON p.id = l.owner_id
WHERE s.created_at >= sqlc.arg('since')::timestamptz
GROUP BY l.id, p.id
ORDER BY shares DESC
LIMIT 10;

-- name: AdminSharesInRange :one
SELECT COUNT(*)::bigint FROM listing_shares WHERE created_at >= sqlc.arg('from_at')::timestamptz AND created_at < sqlc.arg('to_at')::timestamptz;

-- name: AdminAvailabilityStats :one
SELECT
    (SELECT COUNT(*) FROM driver_availability a JOIN profiles p ON p.id = a.profile_id
       WHERE a.until > sqlc.arg('now')::timestamptz AND p.role = 'driver' AND p.blocked_at IS NULL)::bigint AS free_now,
    (SELECT COUNT(*) FROM availability_log l1 WHERE l1.created_at >= sqlc.arg('since')::timestamptz)::bigint AS marks_recent,
    (SELECT COUNT(DISTINCT l2.profile_id) FROM availability_log l2 WHERE l2.created_at >= sqlc.arg('since')::timestamptz)::bigint AS drivers_recent,
    (SELECT COUNT(*) FROM availability_log)::bigint AS marks_total,
    (SELECT COUNT(*) FROM availability_outcomes o1 WHERE o1.outcome = 'found_safar' AND o1.created_at >= sqlc.arg('since')::timestamptz)::bigint AS found_safar_recent,
    (SELECT COUNT(*) FROM availability_outcomes o2 WHERE o2.outcome = 'found_other' AND o2.created_at >= sqlc.arg('since')::timestamptz)::bigint AS found_other_recent,
    (SELECT COUNT(*) FROM availability_outcomes o3 WHERE o3.outcome = 'busy' AND o3.created_at >= sqlc.arg('since')::timestamptz)::bigint AS busy_recent,
    (SELECT COUNT(*) FROM availability_contacts c1 WHERE c1.created_at >= sqlc.arg('since')::timestamptz)::bigint AS calls_recent;

-- name: AdminAvailabilityByRegion :many
SELECT a.region, COUNT(*)::bigint AS total
FROM driver_availability a JOIN profiles p ON p.id = a.profile_id
WHERE a.until > sqlc.arg('now')::timestamptz AND p.role = 'driver' AND p.blocked_at IS NULL
GROUP BY a.region ORDER BY total DESC;

-- name: AdminAvailabilityInRange :one
SELECT COUNT(*)::bigint AS marks, COUNT(DISTINCT profile_id)::bigint AS drivers
FROM availability_log WHERE created_at >= sqlc.arg('from_at')::timestamptz AND created_at < sqlc.arg('to_at')::timestamptz;

-- name: CreateSupportMessage :one
INSERT INTO support_messages (telegram_id, direction, text, admin_telegram_id)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: SupportThreads :many
-- Har bir foydalanuvchi uchun oxirgi xabar + o'qilmaganlar soni (admin panel "Xabarlar")
SELECT * FROM (
  SELECT m.telegram_id, m.text AS last_text, m.direction AS last_direction, m.created_at AS last_at,
         (SELECT COUNT(*) FROM support_messages u WHERE u.telegram_id = m.telegram_id AND u.direction = 'in' AND u.read_at IS NULL)::bigint AS unread,
         p.id AS profile_id, p.first_name, p.last_name, p.username, p.phone, p.role, p.blocked_at
  FROM support_messages m
  LEFT JOIN profiles p ON p.telegram_id = m.telegram_id
  WHERE m.id = (SELECT MAX(x.id) FROM support_messages x WHERE x.telegram_id = m.telegram_id)
) t
ORDER BY (t.unread > 0) DESC, t.last_at DESC
LIMIT $1;

-- name: SupportMessages :many
SELECT * FROM (
  SELECT * FROM support_messages WHERE telegram_id = $1 ORDER BY id DESC LIMIT $2
) t ORDER BY id ASC;

-- name: MarkSupportRead :execrows
UPDATE support_messages SET read_at = now() WHERE telegram_id = $1 AND direction = 'in' AND read_at IS NULL;

-- name: SupportUnread :one
SELECT COUNT(*)::bigint FROM support_messages WHERE direction = 'in' AND read_at IS NULL;

-- Admin: bitta foydalanuvchi sahifasi

-- name: AdminUserStats :one
SELECT
  (SELECT COUNT(*) FROM listings l WHERE l.owner_id = $1)::bigint AS listings_total,
  (SELECT COUNT(*) FROM listings l WHERE l.owner_id = $1 AND l.status = 'active')::bigint AS listings_active,
  (SELECT COUNT(*) FROM listings l WHERE l.owner_id = $1 AND l.close_reason = 'found_safar')::bigint AS found_via_safar,
  (SELECT COUNT(*) FROM contacts c JOIN listings l ON l.id = c.listing_id WHERE l.owner_id = $1)::bigint AS contacts_received,
  (SELECT COUNT(*) FROM contacts c WHERE c.viewer_id = $1)::bigint AS contacts_made,
  (SELECT COALESCE(AVG(r.stars), 0) FROM ratings r WHERE r.to_profile_id = $1)::float8 AS rating,
  (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = $1)::bigint AS rating_count,
  (SELECT COUNT(*) FROM ratings r WHERE r.from_profile_id = $1)::bigint AS ratings_given,
  (SELECT COUNT(*) FROM ratings r WHERE r.to_profile_id = $1 AND 'no_show' = ANY(r.tags))::bigint AS no_shows,
  (SELECT COUNT(*) FROM reports x WHERE x.target_id = $1)::bigint AS reports_against,
  (SELECT COUNT(*) FROM reports x WHERE x.reporter_id = $1)::bigint AS reports_by,
  (SELECT COUNT(*) FROM referrals f WHERE f.inviter_id = $1)::bigint AS invited,
  (SELECT COUNT(*) FROM listing_shares s JOIN listings l ON l.id = s.listing_id WHERE l.owner_id = $1)::bigint AS shares,
  (SELECT COUNT(*) FROM support_messages m WHERE m.direction = 'in' AND m.telegram_id = (SELECT telegram_id FROM profiles WHERE id = $1))::bigint AS messages;

-- name: AdminUserInviter :one
SELECT p.id, p.first_name, p.username, p.telegram_id
FROM referrals f JOIN profiles p ON p.id = f.inviter_id
WHERE f.invitee_id = $1;

-- name: AdminUserRatings :many
-- Kim qanday baho bergan (oxirgilari birinchi)
SELECT r.id, r.stars, r.tags, r.comment, r.created_at,
       p.id AS from_id, p.first_name AS from_name, p.username AS from_username, p.telegram_id AS from_telegram_id, p.role AS from_role,
       l.from_region, l.to_region, l.departs_at
FROM ratings r
JOIN profiles p ON p.id = r.from_profile_id
LEFT JOIN listings l ON l.id = r.listing_id
WHERE r.to_profile_id = $1
ORDER BY r.created_at DESC
LIMIT $2;

-- name: AdminUserListings :many
SELECT id, kind, from_region, to_region, from_district, to_district, departs_at, seats, price, status, close_reason, created_at
FROM listings WHERE owner_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: AdminUserReports :many
-- Unga qarshi shikoyatlar
SELECT r.id, r.reason, r.comment, r.status, r.created_at,
       p.id AS reporter_id, p.first_name AS reporter_name, p.username AS reporter_username, p.telegram_id AS reporter_telegram_id
FROM reports r JOIN profiles p ON p.id = r.reporter_id
WHERE r.target_id = $1
ORDER BY r.created_at DESC
LIMIT $2;

-- name: AdminListingViewers :many
-- Eʼlonni oçib körganlar, oxirgi körgani birinçi
SELECT v.viewer_id AS profile_id, p.first_name, p.last_name, p.username, p.telegram_id, v.last_at AS at, v.views
FROM listing_views v
JOIN profiles p ON p.id = v.viewer_id
WHERE v.listing_id = $1
ORDER BY v.last_at DESC
LIMIT 200;

-- name: AdminListingContacts :many
-- Eʼlondagi qoʻngʻiroq/yoziş tugmasini bosganlar (har odam bir marta yoziladi)
SELECT c.viewer_id AS profile_id, p.first_name, p.last_name, p.username, p.telegram_id, c.created_at AS at
FROM contacts c
JOIN profiles p ON p.id = c.viewer_id
WHERE c.listing_id = $1
ORDER BY c.created_at DESC
LIMIT 200;

-- name: AdminListingAudienceTotals :one
SELECT
    (SELECT COUNT(*) FROM listing_views v WHERE v.listing_id = sqlc.arg('listing_id'))::bigint AS viewers,
    (SELECT COALESCE(SUM(v2.views), 0) FROM listing_views v2 WHERE v2.listing_id = sqlc.arg('listing_id'))::bigint AS opens,
    (SELECT COUNT(*) FROM contacts c WHERE c.listing_id = sqlc.arg('listing_id'))::bigint AS contacts;
