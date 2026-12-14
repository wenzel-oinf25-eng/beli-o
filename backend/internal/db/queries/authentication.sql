-- Concept Authentication. Alias snake_case agar nama field hasil sqlc stabil.

-- name: InsertUser :exec
INSERT INTO "User" ("id", "name", "email", "passwordHash", "role", "createdAt")
VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(email), sqlc.arg(password_hash), sqlc.arg(role)::text::"Role", sqlc.arg(created_at)::timestamp);

-- name: InsertVerifiedUser :exec
INSERT INTO "User" ("id", "name", "email", "passwordHash", "role", "emailVerifiedAt", "createdAt")
VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(email), sqlc.arg(password_hash), sqlc.arg(role)::text::"Role", sqlc.arg(email_verified_at)::timestamp, sqlc.arg(created_at)::timestamp);

-- name: InsertVerificationToken :exec
INSERT INTO "VerificationToken" ("token", "userId", "expiresAt")
VALUES (sqlc.arg(token), sqlc.arg(user_id), sqlc.arg(expires_at)::timestamp);

-- name: GetVerificationTokenForUpdate :one
SELECT "userId" AS user_id, "expiresAt" AS expires_at
FROM "VerificationToken" WHERE "token" = sqlc.arg(token) FOR UPDATE;

-- name: MarkEmailVerified :execrows
UPDATE "User" SET "emailVerifiedAt" = sqlc.arg(verified_at)::timestamp WHERE "id" = sqlc.arg(id);

-- name: DeleteVerificationToken :exec
DELETE FROM "VerificationToken" WHERE "token" = sqlc.arg(token);

-- name: GetUserForLogin :one
SELECT "id" AS id, "passwordHash" AS password_hash, "emailVerifiedAt" AS email_verified_at
FROM "User" WHERE "email" = sqlc.arg(email);

-- name: InsertSession :exec
INSERT INTO "Session" ("id", "userId", "token", "expiresAt")
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(token), sqlc.arg(expires_at)::timestamp);

-- name: DeleteSessionByToken :execrows
DELETE FROM "Session" WHERE "token" = sqlc.arg(token);

-- name: GetSessionUser :one
SELECT "userId" AS user_id FROM "Session" WHERE "token" = sqlc.arg(token) AND "expiresAt" >= sqlc.arg(now)::timestamp;

-- name: GetUserRole :one
SELECT "role"::text AS role FROM "User" WHERE "id" = sqlc.arg(id);

-- name: GetUserProfile :one
SELECT "id" AS id, "name" AS name, "email" AS email, "role"::text AS role FROM "User" WHERE "id" = sqlc.arg(id);

-- name: UpdateUserName :execrows
UPDATE "User" SET "name" = sqlc.arg(name) WHERE "id" = sqlc.arg(id);

-- name: GetPasswordHash :one
SELECT "passwordHash" AS password_hash FROM "User" WHERE "id" = sqlc.arg(id);

-- name: GetPasswordHashForUpdate :one
SELECT "passwordHash" AS password_hash FROM "User" WHERE "id" = sqlc.arg(id) FOR UPDATE;

-- name: UpdatePasswordHash :execrows
UPDATE "User" SET "passwordHash" = sqlc.arg(password_hash) WHERE "id" = sqlc.arg(id);

-- name: DeleteVerificationTokensByUser :exec
DELETE FROM "VerificationToken" WHERE "userId" = sqlc.arg(user_id);

-- name: DeleteSessionsByUser :exec
DELETE FROM "Session" WHERE "userId" = sqlc.arg(user_id);

-- name: AnonymizeUser :exec
UPDATE "User" SET "name" = '', "email" = sqlc.arg(email), "passwordHash" = '' WHERE "id" = sqlc.arg(id);

-- name: ListVerifiedUsers :many
SELECT "id" AS id, "name" AS name, "email" AS email, "role"::text AS role
FROM "User" WHERE "emailVerifiedAt" IS NOT NULL ORDER BY "createdAt", "id";
