-- Concept Community.

-- name: InsertCommunity :exec
INSERT INTO "Community" ("id", "name", "location", "createdAt") VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(location), sqlc.arg(created_at)::timestamp);

-- name: CommunityExists :one
SELECT EXISTS (SELECT 1 FROM "Community" WHERE "id" = sqlc.arg(id));

-- name: InsertCommunityDomain :exec
INSERT INTO "CommunityDomain" ("id", "communityId", "emailDomain") VALUES (sqlc.arg(id), sqlc.arg(community_id), sqlc.arg(email_domain));

-- name: GetCommunityIDByDomain :one
SELECT "communityId" AS community_id FROM "CommunityDomain" WHERE "emailDomain" = sqlc.arg(email_domain);

-- name: DomainExists :one
SELECT EXISTS (SELECT 1 FROM "CommunityDomain" WHERE "emailDomain" = sqlc.arg(email_domain));

-- name: InsertMembership :exec
INSERT INTO "Membership" ("id", "userId", "communityId", "joinedAt")
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(community_id), sqlc.arg(joined_at)::timestamp)
ON CONFLICT ("userId", "communityId") DO NOTHING;

-- name: DeleteMembership :execrows
DELETE FROM "Membership" WHERE "userId" = sqlc.arg(user_id) AND "communityId" = sqlc.arg(community_id);

-- name: ListCommunityMembers :many
SELECT "userId" AS user_id FROM "Membership" WHERE "communityId" = sqlc.arg(community_id) ORDER BY "joinedAt", "id";

-- name: ListCommunitiesOfUser :many
SELECT c."id" AS id, c."name" AS name, c."location" AS location, c."createdAt" AS created_at
FROM "Community" c JOIN "Membership" m ON m."communityId" = c."id"
WHERE m."userId" = sqlc.arg(user_id) ORDER BY c."createdAt", c."id";

-- name: ListFellowMembers :many
SELECT DISTINCT m2."userId" AS user_id
FROM "Membership" m1 JOIN "Membership" m2 ON m2."communityId" = m1."communityId"
WHERE m1."userId" = sqlc.arg(user_id) ORDER BY 1;

-- name: DeleteMembershipsByUser :exec
DELETE FROM "Membership" WHERE "userId" = sqlc.arg(user_id);
