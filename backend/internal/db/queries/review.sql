-- Concept Review. Kuerinya dulu disusun dinamis; sekarang satu kueri statis per bentuk.

-- name: InsertReview :exec
INSERT INTO "Review" ("id", "purchasedItemId", "productId", "buyerId", "rating", "comment", "createdAt")
VALUES (@id, @purchased_item_id, @product_id, @buyer_id, @rating, NULLIF(@comment::text, ''), @created_at::timestamp);

-- name: ListReviewsByProduct :many
SELECT "id" AS id, "purchasedItemId" AS purchased_item_id, "productId" AS product_id, "buyerId" AS buyer_id,
       "rating" AS rating, COALESCE("comment", '')::text AS comment, COALESCE("reply", '')::text AS reply,
       "repliedAt" AS replied_at, "createdAt" AS created_at
FROM "Review" WHERE "productId" = @product_id ORDER BY "createdAt", "id";

-- name: ListReviewsByProducts :many
SELECT "id" AS id, "purchasedItemId" AS purchased_item_id, "productId" AS product_id, "buyerId" AS buyer_id,
       "rating" AS rating, COALESCE("comment", '')::text AS comment, COALESCE("reply", '')::text AS reply,
       "repliedAt" AS replied_at, "createdAt" AS created_at
FROM "Review" WHERE "productId" = ANY(@product_ids::text[]) ORDER BY "createdAt" DESC, "id" DESC;

-- name: GetReview :one
SELECT "id" AS id, "purchasedItemId" AS purchased_item_id, "productId" AS product_id, "buyerId" AS buyer_id,
       "rating" AS rating, COALESCE("comment", '')::text AS comment, COALESCE("reply", '')::text AS reply,
       "repliedAt" AS replied_at, "createdAt" AS created_at
FROM "Review" WHERE "id" = @id;

-- name: RatingSummaryByProducts :many
SELECT "productId" AS product_id, ROUND(AVG("rating")::numeric, 1)::float8 AS avg_rating, COUNT(*)::bigint AS review_count
FROM "Review" WHERE "productId" = ANY(@product_ids::text[]) GROUP BY "productId";

-- name: ReviewExists :one
SELECT EXISTS (SELECT 1 FROM "Review" WHERE "id" = @id);

-- name: SetReviewReply :exec
UPDATE "Review" SET "reply" = @reply, "repliedAt" = @replied_at::timestamp WHERE "id" = @id;

-- name: DeleteReview :execrows
DELETE FROM "Review" WHERE "id" = @id;

-- name: DeleteReviewsByBuyer :exec
DELETE FROM "Review" WHERE "buyerId" = @buyer_id;
