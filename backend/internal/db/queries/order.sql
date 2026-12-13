-- Concept Order. Daftar kolom pesanan diulang di tiap kueri agar tiap kueri mengembalikan baris bertipe sama.

-- name: ListOrdersOfUser :many
SELECT "id" AS id, "buyerId" AS buyer_id, "sellerId" AS seller_id, "status"::text AS status, "handoverType"::text AS handover_type,
       COALESCE("handoverPointId", '')::text AS handover_point_id, COALESCE("address", '')::text AS address, COALESCE("note", '')::text AS note,
       "paymentMethod"::text AS payment_method, "paymentStatus"::text AS payment_status,
       "subtotalIdr" AS subtotal_idr, "serviceFeeIdr" AS service_fee_idr, "deliveryFeeIdr" AS delivery_fee_idr, "totalIdr" AS total_idr, "placedAt" AS placed_at
FROM "Order" WHERE "buyerId" = @user_id OR "sellerId" = @user_id ORDER BY "placedAt", "id";

-- name: ListOrdersPlacedBetween :many
SELECT "id" AS id, "buyerId" AS buyer_id, "sellerId" AS seller_id, "status"::text AS status, "handoverType"::text AS handover_type,
       COALESCE("handoverPointId", '')::text AS handover_point_id, COALESCE("address", '')::text AS address, COALESCE("note", '')::text AS note,
       "paymentMethod"::text AS payment_method, "paymentStatus"::text AS payment_status,
       "subtotalIdr" AS subtotal_idr, "serviceFeeIdr" AS service_fee_idr, "deliveryFeeIdr" AS delivery_fee_idr, "totalIdr" AS total_idr, "placedAt" AS placed_at
FROM "Order" WHERE "placedAt" >= @from_time::timestamp AND "placedAt" <= @to_time::timestamp ORDER BY "placedAt", "id";

-- name: ListOrdersOfSeller :many
SELECT "id" AS id, "buyerId" AS buyer_id, "sellerId" AS seller_id, "status"::text AS status, "handoverType"::text AS handover_type,
       COALESCE("handoverPointId", '')::text AS handover_point_id, COALESCE("address", '')::text AS address, COALESCE("note", '')::text AS note,
       "paymentMethod"::text AS payment_method, "paymentStatus"::text AS payment_status,
       "subtotalIdr" AS subtotal_idr, "serviceFeeIdr" AS service_fee_idr, "deliveryFeeIdr" AS delivery_fee_idr, "totalIdr" AS total_idr, "placedAt" AS placed_at
FROM "Order" WHERE "sellerId" = @seller_id ORDER BY "placedAt", "id";

-- name: GetOrder :one
SELECT "id" AS id, "buyerId" AS buyer_id, "sellerId" AS seller_id, "status"::text AS status, "handoverType"::text AS handover_type,
       COALESCE("handoverPointId", '')::text AS handover_point_id, COALESCE("address", '')::text AS address, COALESCE("note", '')::text AS note,
       "paymentMethod"::text AS payment_method, "paymentStatus"::text AS payment_status,
       "subtotalIdr" AS subtotal_idr, "serviceFeeIdr" AS service_fee_idr, "deliveryFeeIdr" AS delivery_fee_idr, "totalIdr" AS total_idr, "placedAt" AS placed_at
FROM "Order" WHERE "id" = @id;

-- name: GetOrderForUpdate :one
SELECT "id" AS id, "buyerId" AS buyer_id, "sellerId" AS seller_id, "status"::text AS status, "handoverType"::text AS handover_type,
       COALESCE("handoverPointId", '')::text AS handover_point_id, COALESCE("address", '')::text AS address, COALESCE("note", '')::text AS note,
       "paymentMethod"::text AS payment_method, "paymentStatus"::text AS payment_status,
       "subtotalIdr" AS subtotal_idr, "serviceFeeIdr" AS service_fee_idr, "deliveryFeeIdr" AS delivery_fee_idr, "totalIdr" AS total_idr, "placedAt" AS placed_at
FROM "Order" WHERE "id" = @id FOR UPDATE;

-- name: InsertOrder :exec
INSERT INTO "Order" ("id", "buyerId", "sellerId", "status", "handoverType", "handoverPointId", "address", "note",
                     "paymentMethod", "paymentStatus", "subtotalIdr", "serviceFeeIdr", "deliveryFeeIdr", "totalIdr", "placedAt")
VALUES (@id, @buyer_id, @seller_id, 'PENDING', @handover_type::text::"HandoverType", NULLIF(@handover_point_id::text, ''), @address, @note,
        @payment_method::text::"PaymentMethod", 'UNPAID', @subtotal_idr, @service_fee_idr, @delivery_fee_idr, @total_idr, @placed_at::timestamp);

-- name: InsertOrderItem :exec
INSERT INTO "OrderItem" ("id", "orderId", "itemId", "titleSnapshot", "unitPriceIdr", "quantity")
VALUES (@id, @order_id, @item_id, @title_snapshot, @unit_price_idr, @quantity);

-- name: SetOrderState :exec
UPDATE "Order" SET "status" = @status::text::"OrderStatus", "paymentStatus" = @payment_status::text::"PaymentStatus" WHERE "id" = @id;

-- name: ListOrderItemsForCancel :many
SELECT "itemId" AS item_id, "titleSnapshot" AS title_snapshot, "unitPriceIdr" AS unit_price_idr, "quantity" AS quantity
FROM "OrderItem" WHERE "orderId" = @order_id ORDER BY "itemId";

-- name: ListOrderItems :many
SELECT "id" AS id, "orderId" AS order_id, "itemId" AS item_id, "titleSnapshot" AS title_snapshot, "unitPriceIdr" AS unit_price_idr, "quantity" AS quantity
FROM "OrderItem" WHERE "orderId" = @order_id ORDER BY "id";

-- name: IsOrderItemReceivedByBuyer :one
SELECT (o."buyerId" = @buyer_id AND o."status" = 'RECEIVED')::boolean AS received
FROM "OrderItem" i JOIN "Order" o ON o."id" = i."orderId" WHERE i."id" = @order_item_id;

-- name: LockHandoverPointActive :one
SELECT "isActive" AS is_active FROM "HandoverPoint" WHERE "id" = @id FOR SHARE;

-- name: InsertHandoverPoint :exec
INSERT INTO "HandoverPoint" ("id", "name", "description", "isActive", "groupId")
VALUES (@id, @name, @description, TRUE, NULLIF(@group_id::text, ''));

-- name: SetHandoverPointActive :execrows
UPDATE "HandoverPoint" SET "isActive" = @is_active WHERE "id" = @id;

-- name: ListActiveHandoverPoints :many
SELECT "id" AS id, "name" AS name, COALESCE("description", '')::text AS description, "isActive" AS is_active, COALESCE("groupId", '')::text AS group_id
FROM "HandoverPoint" WHERE "isActive" AND COALESCE("groupId", '') = @group_id::text ORDER BY "name", "id";

-- name: UserHasOpenOrders :one
SELECT EXISTS (SELECT 1 FROM "Order" WHERE ("buyerId" = @user_id OR "sellerId" = @user_id) AND "status" IN ('PENDING', 'ACCEPTED', 'READY'));

-- name: ClearOrderAddressAndNote :exec
UPDATE "Order" SET "address" = NULL, "note" = NULL WHERE "buyerId" = @user_id OR "sellerId" = @user_id;
