-- Concept SellerVerification.

-- name: LockSellerVerification :exec
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg(lock_key)::text));

-- name: SellerHasOpenVerification :one
SELECT EXISTS (SELECT 1 FROM "SellerVerification" WHERE "sellerId" = sqlc.arg(seller_id) AND "status" IN ('PENDING', 'APPROVED'));

-- name: InsertSellerVerification :exec
INSERT INTO "SellerVerification" ("id", "sellerId", "status", "evidenceUrl", "submittedAt")
VALUES (sqlc.arg(id), sqlc.arg(seller_id), 'PENDING', sqlc.arg(evidence_url), sqlc.arg(submitted_at)::timestamp);

-- name: GetVerificationStatus :one
SELECT "status"::text AS status FROM "SellerVerification" WHERE "id" = sqlc.arg(id);

-- name: ReviewSellerVerification :execrows
UPDATE "SellerVerification"
SET "status" = sqlc.arg(status)::text::"VerificationStatus", "reviewedBy" = sqlc.arg(reviewed_by),
    "rejectionReason" = NULLIF(sqlc.arg(rejection_reason)::text, ''), "reviewedAt" = sqlc.arg(reviewed_at)::timestamp
WHERE "id" = sqlc.arg(id) AND "status" = 'PENDING';

-- name: LatestStatusOfSeller :one
SELECT "status"::text AS status FROM "SellerVerification"
WHERE "sellerId" = sqlc.arg(seller_id) ORDER BY "submittedAt" DESC, "id" DESC LIMIT 1;

-- name: ListSellerVerifications :many
SELECT "id" AS id, "sellerId" AS seller_id, "status"::text AS status, "evidenceUrl" AS evidence_url,
       COALESCE("reviewedBy", '')::text AS reviewed_by, COALESCE("rejectionReason", '')::text AS rejection_reason,
       "submittedAt" AS submitted_at, "reviewedAt" AS reviewed_at
FROM "SellerVerification"
WHERE (sqlc.arg(status)::text = '' OR "status"::text = sqlc.arg(status)::text)
ORDER BY "submittedAt", "id";

-- name: LatestStatusOfSellers :many
SELECT DISTINCT ON ("sellerId") "sellerId" AS seller_id, "status"::text AS status
FROM "SellerVerification" WHERE "sellerId" = ANY(sqlc.arg(seller_ids)::text[])
ORDER BY "sellerId", "submittedAt" DESC, "id" DESC;
