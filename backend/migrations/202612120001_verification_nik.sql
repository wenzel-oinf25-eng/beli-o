-- +goose Up
-- NIK, jenis barang, dan deskripsi toko dari form verifikasi. NIK hanya dikembalikan API ke ADMIN
-- (GET /admin/verifications) bersama foto KTP yang juga tersimpan di PostgreSQL (VerificationDocument).
ALTER TABLE "SellerVerification"
    ADD COLUMN "nik" TEXT,
    ADD COLUMN "category" TEXT,
    ADD COLUMN "shopDesc" TEXT;

-- +goose Down
ALTER TABLE "SellerVerification" DROP COLUMN "shopDesc", DROP COLUMN "category", DROP COLUMN "nik";
