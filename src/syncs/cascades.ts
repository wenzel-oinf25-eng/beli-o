import type { Concepts } from "./app";
import { domainOf } from "./pure";
import type { Bus } from "./engine";
import type { Line } from "@/concepts/order";

type Reg = (bus: Bus, c: Concepts) => void;
type Args = unknown[];

export const s01InitPreferenceOnRegister: Reg = (bus, c) =>
  bus.on("Authentication.register", async (_a, r) => { await c.preference.initialize((r as { user: string }).user); });

export const s02JoinCommunityOnVerify: Reg = (bus, c) =>
  bus.on("Authentication.verifyEmail", async (_a, r) => {
    const { user, email } = r as { user: string; email: string };
    if (await c.community.matchesDomain(domainOf(email))) await c.community.joinByDomain(user, domainOf(email));
  });

export const s11ReduceStockOnPlace: Reg = (bus, c) =>
  bus.on("Order.place", async (_a, orderId) => {
    for (const l of (await c.order.get(orderId as string)).items) await c.product.reduceStock(l.item, l.quantity);
  });

export const s12RemoveOrderedItemsFromCart: Reg = (bus, c) =>
  bus.on("Order.place", async (a: Args) => { await c.cart.removeItems(a[0] as string, (a[2] as Line[]).map((l) => l.item)); });

export const s13RestoreStockOnCancel: Reg = (bus, c) =>
  bus.on("Order.cancel", async (a: Args) => {
    for (const l of (await c.order.get(a[0] as string)).items) await c.product.restoreStock(l.item, l.quantity);
  });

export const s20EndPromotionsOnTakedown: Reg = (bus, c) =>
  bus.on("Product.takeDown", async (a: Args) => { await c.promotion.cancelForListing(a[0] as string); });

export const s24CleanPreferenceOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.preference.remove(a[0] as string); });
export const s25CleanCartOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.cart.deleteCart(a[0] as string); });
export const s26CleanMembershipOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.community.removeUser(a[0] as string); });
export const s27CleanReviewsOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.review.removeByBuyer(a[0] as string); });
export const s28AnonymizeOrdersOnDelete: Reg = (bus, c) => bus.on("Authentication.deleteAccount", async (a: Args) => { await c.order.anonymize(a[0] as string); });

export const allCascades: Reg[] = [
  s01InitPreferenceOnRegister, s02JoinCommunityOnVerify, s11ReduceStockOnPlace, s12RemoveOrderedItemsFromCart,
  s13RestoreStockOnCancel, s20EndPromotionsOnTakedown, s24CleanPreferenceOnDelete, s25CleanCartOnDelete,
  s26CleanMembershipOnDelete, s27CleanReviewsOnDelete, s28AnonymizeOrdersOnDelete,
];
