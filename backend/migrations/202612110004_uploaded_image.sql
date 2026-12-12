-- +goose Up
-- Concept Upload: gambar unggahan (produk = public, foto identitas = private) disimpan di PostgreSQL.
CREATE TABLE "UploadedImage" (
    "id" TEXT NOT NULL,
    "ownerId" TEXT NOT NULL,
    "purpose" TEXT NOT NULL CHECK ("purpose" IN ('public', 'private')),
    "contentType" TEXT NOT NULL,
    "data" BYTEA NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "UploadedImage_pkey" PRIMARY KEY ("id")
);
CREATE INDEX "UploadedImage_ownerId_idx" ON "UploadedImage"("ownerId");

-- +goose Down
DROP TABLE IF EXISTS "UploadedImage";
