-- Concept Cart.

-- name: EnsureCart :exec
INSERT INTO "Cart" ("id", "buyerId", "updatedAt") VALUES (sqlc.arg(id), sqlc.arg(buyer_id), NOW()) ON CONFLICT ("buyerId") DO NOTHING;

-- name: LockCartByBuyer :one
SELECT "id" AS id FROM "Cart" WHERE "buyerId" = sqlc.arg(buyer_id) FOR UPDATE;

-- name: GetCartIDByBuyer :one
SELECT "id" AS id FROM "Cart" WHERE "buyerId" = sqlc.arg(buyer_id);

-- name: UpsertCartItem :exec
INSERT INTO "CartItem" ("id", "cartId", "itemId", "quantity") VALUES (sqlc.arg(id), sqlc.arg(cart_id), sqlc.arg(item_id), sqlc.arg(quantity))
ON CONFLICT ("cartId", "itemId") DO UPDATE SET "quantity" = "CartItem"."quantity" + EXCLUDED."quantity";

-- name: TouchCartByID :exec
UPDATE "Cart" SET "updatedAt" = NOW() WHERE "id" = sqlc.arg(id);

-- name: TouchCartByBuyer :exec
UPDATE "Cart" SET "updatedAt" = NOW() WHERE "buyerId" = sqlc.arg(buyer_id);

-- name: SetCartItemQuantity :execrows
UPDATE "CartItem" AS ci SET "quantity" = sqlc.arg(quantity)
FROM "Cart" AS c
WHERE ci."id" = sqlc.arg(cart_item_id) AND ci."cartId" = c."id" AND c."buyerId" = sqlc.arg(buyer_id);

-- name: CartItemExists :one
SELECT EXISTS (SELECT 1 FROM "CartItem" AS ci JOIN "Cart" AS c ON c."id" = ci."cartId" WHERE ci."id" = sqlc.arg(cart_item_id));

-- name: DeleteCartItemOfBuyer :execrows
DELETE FROM "CartItem" AS ci USING "Cart" AS c
WHERE ci."id" = sqlc.arg(cart_item_id) AND ci."cartId" = c."id" AND c."buyerId" = sqlc.arg(buyer_id);

-- name: DeleteCartItemsByItemIDs :exec
DELETE FROM "CartItem" WHERE "cartId" = sqlc.arg(cart_id) AND "itemId" = ANY(sqlc.arg(item_ids)::text[]);

-- name: DeleteAllCartItemsOfBuyer :execrows
DELETE FROM "CartItem" WHERE "cartId" = (SELECT "id" FROM "Cart" WHERE "buyerId" = sqlc.arg(buyer_id));

-- name: CartExistsForBuyer :one
SELECT EXISTS (SELECT 1 FROM "Cart" WHERE "buyerId" = sqlc.arg(buyer_id));

-- name: ListCartItems :many
SELECT "id" AS id, "cartId" AS cart_id, "itemId" AS item_id, "quantity" AS quantity
FROM "CartItem" WHERE "cartId" = sqlc.arg(cart_id) ORDER BY "id";

-- name: DeleteCartByBuyer :exec
DELETE FROM "Cart" WHERE "buyerId" = sqlc.arg(buyer_id);

-- name: TakeCartItemExact :execrows
DELETE FROM "CartItem"
WHERE "cartId" = (SELECT "id" FROM "Cart" WHERE "buyerId" = sqlc.arg(buyer_id)) AND "itemId" = sqlc.arg(item_id) AND "quantity" = sqlc.arg(quantity);
