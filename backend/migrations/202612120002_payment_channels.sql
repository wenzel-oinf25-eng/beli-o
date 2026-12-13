-- +goose Up
-- PAYLATER_SIM menjadi metode bayar baru; kanal pembayaran penjual dan penyedia pilihan per pesanan
-- disimpan di tabel milik concept PaymentChannel (tabel "Order" tidak diubah).
ALTER TYPE "PaymentMethod" ADD VALUE IF NOT EXISTS 'PAYLATER_SIM';

CREATE TABLE "PaymentChannel" (
    "id"          TEXT NOT NULL,
    "sellerId"    TEXT NOT NULL,
    "method"      TEXT NOT NULL,
    "provider"    TEXT NOT NULL,
    "accountName" TEXT NOT NULL DEFAULT '',
    "accountNo"   TEXT NOT NULL DEFAULT '',
    CONSTRAINT "PaymentChannel_pkey" PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "PaymentChannel_sellerId_method_provider_key" ON "PaymentChannel"("sellerId", "method", "provider");

CREATE TABLE "PaymentSelection" (
    "orderId"  TEXT NOT NULL,
    "provider" TEXT NOT NULL,
    CONSTRAINT "PaymentSelection_pkey" PRIMARY KEY ("orderId")
);

-- +goose Down
DROP TABLE IF EXISTS "PaymentSelection";
DROP TABLE IF EXISTS "PaymentChannel";
-- Nilai enum PAYLATER_SIM tidak bisa dihapus dari tipe PostgreSQL; dibiarkan.
