-- +goose Up
-- Form verifikasi penjual lengkap: isian terstruktur dan foto identitas (disimpan di PostgreSQL, hanya admin dan pemilik yang bisa membaca lewat API).
CREATE TABLE "VerificationDocument" (
    "id" TEXT NOT NULL,
    "sellerId" TEXT NOT NULL,
    "contentType" TEXT NOT NULL,
    "data" BYTEA NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "VerificationDocument_pkey" PRIMARY KEY ("id")
);
CREATE INDEX "VerificationDocument_sellerId_idx" ON "VerificationDocument"("sellerId");

ALTER TABLE "SellerVerification"
    ADD COLUMN "storeName" TEXT,
    ADD COLUMN "ownerName" TEXT,
    ADD COLUMN "phone" TEXT,
    ADD COLUMN "idType" TEXT,
    ADD COLUMN "reason" TEXT,
    ADD COLUMN "idDocumentId" TEXT,
    ADD COLUMN "storeDocumentId" TEXT;

-- +goose Down
ALTER TABLE "SellerVerification"
    DROP COLUMN "storeDocumentId", DROP COLUMN "idDocumentId", DROP COLUMN "reason",
    DROP COLUMN "idType", DROP COLUMN "phone", DROP COLUMN "ownerName", DROP COLUMN "storeName";
DROP TABLE IF EXISTS "VerificationDocument";
