-- Concept Promotion (promosi, pengaturan slot, dan preferensi notifikasi promo).

-- name: InsertPromotionSettingDefault :exec
INSERT INTO "PromotionSetting" ("id", "totalSlots", "smallSellerSharePercent", "updatedAt")
VALUES (1, @total_slots, @small_seller_share_percent, @updated_at::timestamp) ON CONFLICT ("id") DO NOTHING;

-- name: LockPromotionSetting :one
SELECT "totalSlots" AS total_slots, "smallSellerSharePercent" AS small_seller_share_percent
FROM "PromotionSetting" WHERE "id" = 1 FOR UPDATE;

-- name: GetPromotionSetting :one
SELECT "totalSlots" AS total_slots, "smallSellerSharePercent" AS small_seller_share_percent, "updatedAt" AS updated_at
FROM "PromotionSetting" WHERE "id" = 1;

-- name: SetPromotionTotalSlots :exec
UPDATE "PromotionSetting" SET "totalSlots" = @value, "updatedAt" = @updated_at::timestamp WHERE "id" = 1;

-- name: SetPromotionSmallSellerShare :exec
UPDATE "PromotionSetting" SET "smallSellerSharePercent" = @value, "updatedAt" = @updated_at::timestamp WHERE "id" = 1;

-- name: ListingHasActivePromotion :one
SELECT EXISTS (SELECT 1 FROM "Promotion" WHERE "listingId" = @listing_id AND "status" = 'ACTIVE');

-- name: CountActivePromotions :one
SELECT COUNT(*)::bigint AS active, (COUNT(*) FILTER (WHERE NOT "smallSeller"))::bigint AS big
FROM "Promotion" WHERE "status" = 'ACTIVE';

-- name: InsertPromotion :exec
INSERT INTO "Promotion" ("id", "listingId", "sellerId", "smallSeller", "startsAt", "endsAt", "status")
VALUES (@id, @listing_id, @seller_id, @small_seller, @starts_at::timestamp, @ends_at::timestamp, 'ACTIVE');

-- name: ListPromotionsBySeller :many
SELECT "id" AS id, "listingId" AS listing_id, "sellerId" AS seller_id, "smallSeller" AS small_seller,
       "startsAt" AS starts_at, "endsAt" AS ends_at, "status"::text AS status
FROM "Promotion" WHERE "sellerId" = @seller_id ORDER BY "startsAt", "id";

-- name: GetPromotionOwnerStatus :one
SELECT "sellerId" AS seller_id, "status"::text AS status FROM "Promotion" WHERE "id" = @id;

-- name: CancelPromotion :execrows
UPDATE "Promotion" SET "status" = 'CANCELLED' WHERE "id" = @id AND "status" = 'ACTIVE';

-- name: CancelPromotionsForListing :exec
UPDATE "Promotion" SET "status" = 'CANCELLED' WHERE "listingId" = @listing_id AND "status" = 'ACTIVE';

-- name: ExpireDuePromotions :execrows
UPDATE "Promotion" SET "status" = 'EXPIRED' WHERE "status" = 'ACTIVE' AND "endsAt" < @now::timestamp;

-- name: ListPromotedAmong :many
SELECT DISTINCT "listingId" AS listing_id FROM "Promotion"
WHERE "listingId" = ANY(@listing_ids::text[]) AND "status" = 'ACTIVE' AND "startsAt" <= @now::timestamp AND "endsAt" >= @now::timestamp;

-- name: InsertDefaultPreference :exec
INSERT INTO "Preference" ("userId", "personalizationEnabled", "promoNotificationFrequency", "updatedAt")
VALUES (@user_id, false, 'OFF', @updated_at::timestamp) ON CONFLICT ("userId") DO NOTHING;

-- name: PreferenceExists :one
SELECT EXISTS (SELECT 1 FROM "Preference" WHERE "userId" = @user_id);

-- name: SetPersonalization :execrows
UPDATE "Preference" SET "personalizationEnabled" = @enabled, "updatedAt" = @updated_at::timestamp WHERE "userId" = @user_id;

-- name: SetPromoFrequency :execrows
UPDATE "Preference" SET "promoNotificationFrequency" = @frequency::text::"NotifFrequency", "updatedAt" = @updated_at::timestamp WHERE "userId" = @user_id;

-- name: GetPreference :one
SELECT "personalizationEnabled" AS personalization_enabled, "promoNotificationFrequency"::text AS promo_notification_frequency, "updatedAt" AS updated_at
FROM "Preference" WHERE "userId" = @user_id;

-- name: DeletePreference :exec
DELETE FROM "Preference" WHERE "userId" = @user_id;
