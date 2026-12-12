-- +goose Up
-- Concept Chat: pesan pembeli-penjual. Percakapan = pasangan (buyerId, sellerId).
CREATE TABLE "ChatMessage" (
    "id" TEXT NOT NULL,
    "buyerId" TEXT NOT NULL,
    "sellerId" TEXT NOT NULL,
    "senderId" TEXT NOT NULL,
    "body" TEXT NOT NULL,
    "readAt" TIMESTAMP(3),
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "ChatMessage_pkey" PRIMARY KEY ("id")
);
CREATE INDEX "ChatMessage_buyerId_sellerId_idx" ON "ChatMessage"("buyerId", "sellerId");
CREATE INDEX "ChatMessage_sellerId_idx" ON "ChatMessage"("sellerId");

-- +goose Down
DROP TABLE IF EXISTS "ChatMessage";
