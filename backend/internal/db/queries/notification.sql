-- Concept Notification. Kolom diberi alias snake_case agar nama field hasil sqlc stabil (user_id -> UserID).

-- name: InsertNotification :exec
INSERT INTO "Notification" ("id", "userId", "kind", "orderId", "createdAt")
VALUES (@id, @user_id, @kind, NULLIF(@order_id::text, ''), @created_at::timestamp);

-- name: ListNotifications :many
SELECT "id" AS id, "userId" AS user_id, "kind" AS kind, COALESCE("orderId", '')::text AS order_id,
       "readAt" AS read_at, "createdAt" AS created_at
FROM "Notification"
WHERE "userId" = @user_id
ORDER BY "createdAt" DESC, "id" DESC
LIMIT @row_limit;

-- name: CountUnreadNotifications :one
SELECT COUNT(*)::bigint FROM "Notification" WHERE "userId" = @user_id AND "readAt" IS NULL;

-- name: MarkNotificationRead :execrows
UPDATE "Notification" SET "readAt" = COALESCE("readAt", @read_at::timestamp)
WHERE "id" = @id AND "userId" = @user_id;

-- name: MarkAllNotificationsRead :exec
UPDATE "Notification" SET "readAt" = @read_at::timestamp WHERE "userId" = @user_id AND "readAt" IS NULL;

-- name: DeleteNotificationsByUser :exec
DELETE FROM "Notification" WHERE "userId" = @user_id;
