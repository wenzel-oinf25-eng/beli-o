-- Concept Notification. Kolom diberi alias snake_case agar nama field hasil sqlc stabil (user_id -> UserID).

-- name: InsertNotification :exec
INSERT INTO "Notification" ("id", "userId", "kind", "orderId", "createdAt")
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(kind), NULLIF(sqlc.arg(order_id)::text, ''), sqlc.arg(created_at)::timestamp);

-- name: ListNotifications :many
SELECT "id" AS id, "userId" AS user_id, "kind" AS kind, COALESCE("orderId", '')::text AS order_id,
       "readAt" AS read_at, "createdAt" AS created_at
FROM "Notification"
WHERE "userId" = sqlc.arg(user_id)
ORDER BY "createdAt" DESC, "id" DESC
LIMIT sqlc.arg(row_limit);

-- name: CountUnreadNotifications :one
SELECT COUNT(*)::bigint FROM "Notification" WHERE "userId" = sqlc.arg(user_id) AND "readAt" IS NULL;

-- name: MarkNotificationRead :execrows
UPDATE "Notification" SET "readAt" = COALESCE("readAt", sqlc.arg(read_at)::timestamp)
WHERE "id" = sqlc.arg(id) AND "userId" = sqlc.arg(user_id);

-- name: MarkAllNotificationsRead :exec
UPDATE "Notification" SET "readAt" = sqlc.arg(read_at)::timestamp WHERE "userId" = sqlc.arg(user_id) AND "readAt" IS NULL;

-- name: DeleteNotificationsByUser :exec
DELETE FROM "Notification" WHERE "userId" = sqlc.arg(user_id);
