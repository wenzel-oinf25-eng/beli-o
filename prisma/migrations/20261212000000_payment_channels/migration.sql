-- AlterEnum
ALTER TYPE "PaymentMethod" ADD VALUE 'PAYLATER_SIM';

-- AlterTable
ALTER TABLE "Order" ADD COLUMN "paymentProvider" TEXT;

-- CreateTable
CREATE TABLE "PaymentChannel" (
    "id" TEXT NOT NULL,
    "sellerId" TEXT NOT NULL,
    "method" TEXT NOT NULL,
    "provider" TEXT NOT NULL,
    "accountName" TEXT,
    "accountNo" TEXT,

    CONSTRAINT "PaymentChannel_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE INDEX "PaymentChannel_sellerId_idx" ON "PaymentChannel"("sellerId");

-- CreateIndex
CREATE UNIQUE INDEX "PaymentChannel_sellerId_method_provider_key" ON "PaymentChannel"("sellerId", "method", "provider");
