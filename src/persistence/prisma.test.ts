import { afterAll, describe, expect, it } from "vitest";
import { makeClient } from "@/lib/db";
import { createApp } from "@/syncs/app";
import { runSyncScenarios } from "@/syncs/scenarios";
import { prismaStores } from "./prisma";

const url = process.env.DATABASE_URL_TEST;
const TABLES = ["Session", "VerificationToken", "User", "ProductCategory", "Category", "Product", "CartItem", "Cart", "OrderItem", "Order", "HandoverPoint", "Review", "Promotion", "PromotionSetting", "Preference", "SellerVerification", "CommunityDomain", "Membership", "Community"];

// Dilewati bila DATABASE_URL_TEST tidak diisi (mis. CI tanpa Postgres).
describe.skipIf(!url)("penyimpanan Prisma", () => {
  const db = makeClient(url);
  afterAll(() => db.$disconnect());
  const fresh = async () => {
    await db.$executeRawUnsafe(`TRUNCATE ${TABLES.map((t) => `"${t}"`).join(", ")} CASCADE`);
    return createApp({ stores: prismaStores(db) });
  };

  runSyncScenarios("sync di atas Prisma", fresh);

  it("transaksi: kegagalan membatalkan seluruh perubahan (S11 sampai S13 atomik)", async () => {
    const app = await fresh();
    const c = app.concepts;
    const seller = (await c.authentication.register("S", "s@x.id", "rahasia123", "SELLER")).user;
    const buyer = (await c.authentication.register("B", "b@x.id", "rahasia123", "BUYER")).user;
    const p = await c.product.create(seller, { title: "A", description: "", priceIdr: 1000, stock: 1, imageUrl: "", categoryIds: [] });
    await c.cart.addItem(buyer, p, 1);
    await expect(
      db.$transaction(async (tx) => {
        const t = createApp({ stores: prismaStores(tx as unknown as Parameters<typeof prismaStores>[0]) }).concepts;
        await t.order.place(buyer, seller, [{ item: p, titleSnapshot: "A", unitPriceIdr: 1000, quantity: 1 }], "ADDRESS", undefined, "jl", "", "COD", 0, 0);
        await t.product.reduceStock(p, 5); // gagal: stok tidak cukup
      }),
    ).rejects.toMatchObject({ code: "CONFLICT" });
    expect(await c.order.list(buyer)).toEqual([]);
    expect((await c.product.get(p)).stock).toBe(1);
    expect((await c.cart.summary(buyer)).length).toBe(1);
  });

  it("pengaturan promosi tersimpan antar instance", async () => {
    const a = await fresh();
    await a.concepts.promotion.setTotalSlots(7);
    const b = createApp({ stores: prismaStores(db) });
    expect((await b.concepts.promotion.getSetting()).totalSlots).toBe(7);
  });
});
