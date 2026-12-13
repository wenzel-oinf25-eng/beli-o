-- Concept Authentication. Alias snake_case agar nama field hasil sqlc stabil.

-- name: InsertUser :exec
INSERT INTO "User" ("id", "name", "email", "passwordHash", "role", "createdAt")
VALUES (@id, @name, @email, @password_hash, @role::text::"Role", @created_at::timestamp);

-- name: InsertVerifiedUser :exec
INSERT INTO "User" ("id", "name", "email", "passwordHash", "role", "emailVerifiedAt", "createdAt")
VALUES (@id, @name, @email, @password_hash, @role::text::"Role", @email_verified_at::timestamp, @created_at::timestamp);

-- name: InsertVerificationToken :exec
INSERT INTO "VerificationToken" ("token", "userId", "expiresAt")
VALUES (@token, @user_id, @expires_at::timestamp);

-- name: GetVerificationTokenForUpdate :one
SELECT "userId" AS user_id, "expiresAt" AS expires_at
FROM "VerificationToken" WHERE "token" = @token FOR UPDATE;

-- name: MarkEmailVerified :execrows
UPDATE "User" SET "emailVerifiedAt" = @verified_at::timestamp WHERE "id" = @id;

-- name: DeleteVerificationToken :exec
DELETE FROM "VerificationToken" WHERE "token" = @token;

-- name: GetUserForLogin :one
SELECT "id" AS id, "passwordHash" AS password_hash, "emailVerifiedAt" AS email_verified_at
FROM "User" WHERE "email" = @email;

-- name: InsertSession :exec
INSERT INTO "Session" ("id", "userId", "token", "expiresAt")
VALUES (@id, @user_id, @token, @expires_at::timestamp);

-- name: DeleteSessionByToken :execrows
DELETE FROM "Session" WHERE "token" = @token;

-- name: GetSessionUser :one
SELECT "userId" AS user_id FROM "Session" WHERE "token" = @token AND "expiresAt" >= @now::timestamp;

-- name: GetUserRole :one
SELECT "role"::text AS role FROM "User" WHERE "id" = @id;

-- name: GetUserProfile :one
SELECT "id" AS id, "name" AS name, "email" AS email, "role"::text AS role FROM "User" WHERE "id" = @id;

-- name: UpdateUserName :execrows
UPDATE "User" SET "name" = @name WHERE "id" = @id;

-- name: GetPasswordHash :one
SELECT "passwordHash" AS password_hash FROM "User" WHERE "id" = @id;

-- name: GetPasswordHashForUpdate :one
SELECT "passwordHash" AS password_hash FROM "User" WHERE "id" = @id FOR UPDATE;

-- name: UpdatePasswordHash :execrows
UPDATE "User" SET "passwordHash" = @password_hash WHERE "id" = @id;

-- name: DeleteVerificationTokensByUser :exec
DELETE FROM "VerificationToken" WHERE "userId" = @user_id;

-- name: DeleteSessionsByUser :exec
DELETE FROM "Session" WHERE "userId" = @user_id;

-- name: AnonymizeUser :exec
UPDATE "User" SET "name" = '', "email" = @email, "passwordHash" = '' WHERE "id" = @id;

-- name: ListVerifiedUsers :many
SELECT "id" AS id, "name" AS name, "email" AS email, "role"::text AS role
FROM "User" WHERE "emailVerifiedAt" IS NOT NULL ORDER BY "createdAt", "id";
