-- Concept Product. Pencarian yang dulu dibangun dinamis sekarang satu kueri dengan filter opsional (sqlc.narg).

-- name: ListProductCategories :many
SELECT "productId" AS product_id, "categoryId" AS category_id
FROM "ProductCategory" WHERE "productId" = ANY(@product_ids::text[]) ORDER BY "categoryId";

-- name: ListExistingCategoryIDs :many
SELECT "id" AS id FROM "Category" WHERE "id" = ANY(@ids::text[]);

-- name: ListCategories :many
SELECT "id" AS id, "name" AS name FROM "Category" ORDER BY "name", "id";

-- name: InsertCategory :exec
INSERT INTO "Category" ("id", "name") VALUES (@id, @name);

-- name: InsertProduct :exec
INSERT INTO "Product" ("id", "sellerId", "title", "description", "priceIdr", "stock", "imageUrl", "status", "createdAt")
VALUES (@id, @seller_id, @title, @description, @price_idr, @stock, NULLIF(@image_url::text, ''), 'ACTIVE', @created_at::timestamp);

-- name: DeleteProductCategories :exec
DELETE FROM "ProductCategory" WHERE "productId" = @product_id;

-- name: InsertProductCategory :exec
INSERT INTO "ProductCategory" ("productId", "categoryId") VALUES (@product_id, @category_id);

-- name: LockProductOwnerStatus :one
SELECT "sellerId" AS seller_id, "status"::text AS status FROM "Product" WHERE "id" = @id FOR UPDATE;

-- name: UpdateProductFields :exec
UPDATE "Product" SET "title" = @title, "description" = @description, "priceIdr" = @price_idr, "stock" = @stock,
       "imageUrl" = NULLIF(@image_url::text, '')
WHERE "id" = @id;

-- name: TransitionProductStatus :execrows
UPDATE "Product" SET "status" = @to_status::text::"ProductStatus"
WHERE "id" = @id AND "sellerId" = @seller_id AND "status" = @from_status::text::"ProductStatus";

-- name: GetProductSeller :one
SELECT "sellerId" AS seller_id FROM "Product" WHERE "id" = @id;

-- name: GetProduct :one
SELECT p."id" AS id, p."sellerId" AS seller_id, p."title" AS title, p."description" AS description, p."priceIdr" AS price_idr, p."stock" AS stock,
       COALESCE(p."imageUrl", '')::text AS image_url, p."status"::text AS status, COALESCE(p."takedownReason", '')::text AS takedown_reason, p."createdAt" AS created_at
FROM "Product" p WHERE p."id" = @id;

-- name: GetProducts :many
SELECT p."id" AS id, p."sellerId" AS seller_id, p."title" AS title, p."description" AS description, p."priceIdr" AS price_idr, p."stock" AS stock,
       COALESCE(p."imageUrl", '')::text AS image_url, p."status"::text AS status, COALESCE(p."takedownReason", '')::text AS takedown_reason, p."createdAt" AS created_at
FROM "Product" p WHERE p."id" = ANY(@ids::text[]);

-- name: SearchProducts :many
SELECT p."id" AS id, p."sellerId" AS seller_id, p."title" AS title, p."description" AS description, p."priceIdr" AS price_idr, p."stock" AS stock,
       COALESCE(p."imageUrl", '')::text AS image_url, p."status"::text AS status, COALESCE(p."takedownReason", '')::text AS takedown_reason, p."createdAt" AS created_at
FROM "Product" p
WHERE p."status" = 'ACTIVE'
  AND (sqlc.narg(like_pattern)::text IS NULL
       OR LOWER(p."title") LIKE sqlc.narg(like_pattern)::text ESCAPE '\'
       OR LOWER(p."description") LIKE sqlc.narg(like_pattern)::text ESCAPE '\')
  AND (sqlc.narg(category_id)::text IS NULL
       OR EXISTS (SELECT 1 FROM "ProductCategory" pc WHERE pc."productId" = p."id" AND pc."categoryId" = sqlc.narg(category_id)::text))
  AND (NOT @filter_by_seller::boolean OR p."sellerId" = ANY(@seller_ids::text[]))
  AND (sqlc.narg(min_price_idr)::int IS NULL OR p."priceIdr" >= sqlc.narg(min_price_idr)::int)
  AND (sqlc.narg(max_price_idr)::int IS NULL OR p."priceIdr" <= sqlc.narg(max_price_idr)::int)
ORDER BY p."createdAt" DESC, p."id" DESC
LIMIT @row_limit OFFSET @row_offset;

-- name: ListProductsBySeller :many
SELECT p."id" AS id, p."sellerId" AS seller_id, p."title" AS title, p."description" AS description, p."priceIdr" AS price_idr, p."stock" AS stock,
       COALESCE(p."imageUrl", '')::text AS image_url, p."status"::text AS status, COALESCE(p."takedownReason", '')::text AS takedown_reason, p."createdAt" AS created_at
FROM "Product" p
WHERE p."sellerId" = @seller_id AND (@status::text = '' OR p."status"::text = @status::text)
ORDER BY p."createdAt" DESC, p."id" DESC;

-- name: GetProductStatus :one
SELECT "status"::text AS status FROM "Product" WHERE "id" = @id;

-- name: TakeDownProduct :execrows
UPDATE "Product" SET "status" = 'TAKEN_DOWN', "takedownReason" = @reason WHERE "id" = @id AND "status" <> 'TAKEN_DOWN';

-- name: ReduceStock :execrows
UPDATE "Product" SET "stock" = "stock" - @quantity WHERE "id" = @id AND "stock" >= @quantity;

-- name: ProductExists :one
SELECT EXISTS (SELECT 1 FROM "Product" WHERE "id" = @id);

-- name: RestoreStock :execrows
UPDATE "Product" SET "stock" = "stock" + @quantity WHERE "id" = @id;

-- name: ReserveStock :execrows
UPDATE "Product" SET "stock" = "stock" - @quantity WHERE "id" = @id AND "status" = 'ACTIVE' AND "stock" >= @quantity;
