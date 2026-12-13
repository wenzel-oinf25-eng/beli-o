-- Concept SellerVerification.

-- name: LockSellerVerification :exec
SELECT pg_advisory_xact_lock(hashtext(@lock_key::text));

-- name: SellerHasOpenVerification :one
SELECT EXISTS (SELECT 1 FROM "SellerVerification" WHERE "sellerId" = @seller_id AND "status" IN ('PENDING', 'APPROVED'));

-- name: InsertSellerVerification :exec
INSERT INTO "SellerVerification" ("id", "sellerId", "status", "evidenceUrl", "submittedAt")
VALUES (@id, @seller_id, 'PENDING', @evidence_url, @submitted_at::timestamp);

-- name: GetVerificationStatus :one
SELECT "status"::text AS status FROM "SellerVerification" WHERE "id" = @id;

-- name: ReviewSellerVerification :execrows
UPDATE "SellerVerification"
SET "status" = @status::text::"VerificationStatus", "reviewedBy" = @reviewed_by,
    "rejectionReason" = NULLIF(@rejection_reason::text, ''), "reviewedAt" = @reviewed_at::timestamp
WHERE "id" = @id AND "status" = 'PENDING';

-- name: LatestStatusOfSeller :one
SELECT "status"::text AS status FROM "SellerVerification"
WHERE "sellerId" = @seller_id ORDER BY "submittedAt" DESC, "id" DESC LIMIT 1;

-- name: ListSellerVerifications :many
SELECT "id" AS id, "sellerId" AS seller_id, "status"::text AS status, "evidenceUrl" AS evidence_url,
       COALESCE("reviewedBy", '')::text AS reviewed_by, COALESCE("rejectionReason", '')::text AS rejection_reason,
       "submittedAt" AS submitted_at, "reviewedAt" AS reviewed_at
FROM "SellerVerification"
WHERE (@status::text = '' OR "status"::text = @status::text)
ORDER BY "submittedAt", "id";

-- name: LatestStatusOfSellers :many
SELECT DISTINCT ON ("sellerId") "sellerId" AS seller_id, "status"::text AS status
FROM "SellerVerification" WHERE "sellerId" = ANY(@seller_ids::text[])
ORDER BY "sellerId", "submittedAt" DESC, "id" DESC;
