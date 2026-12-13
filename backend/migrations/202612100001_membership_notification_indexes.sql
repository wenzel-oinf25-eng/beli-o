-- +goose Up
-- Indeks untuk kueri yang kini berjalan di PostgreSQL (keanggotaan komunitas dan daftar notifikasi).
CREATE INDEX IF NOT EXISTS "Membership_communityId_idx" ON "Membership"("communityId");
CREATE INDEX IF NOT EXISTS "Membership_userId_idx" ON "Membership"("userId");
CREATE INDEX IF NOT EXISTS "Notification_userId_createdAt_idx" ON "Notification"("userId", "createdAt" DESC);
CREATE INDEX IF NOT EXISTS "OrderItem_orderId_idx" ON "OrderItem"("orderId");
CREATE INDEX IF NOT EXISTS "Promotion_sellerId_idx" ON "Promotion"("sellerId");

-- +goose Down
DROP INDEX IF EXISTS "Promotion_sellerId_idx";
DROP INDEX IF EXISTS "OrderItem_orderId_idx";
DROP INDEX IF EXISTS "Notification_userId_createdAt_idx";
DROP INDEX IF EXISTS "Membership_userId_idx";
DROP INDEX IF EXISTS "Membership_communityId_idx";
