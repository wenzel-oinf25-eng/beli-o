import { requires } from "@/lib/errors";
import { CATALOG } from "@/lib/payment-catalog";
import type { Concepts } from "../app";
import { feeFor, type HandoverType, SERVICE_FEE_IDR } from "../constants";
import type { Helpers } from "./helpers";

/** Pesanan, laporan dan statistik penjual (Daud): S8, S9, S10, S29, S30. */
export function orderRequests(c: Concepts, h: Helpers) {
  const { userOf, asRole, cartGroups } = h;
  return {
    /** S8. */
    async getQuote(session: string, handoverType: HandoverType) {
      const { groups } = await cartGroups(await userOf(session));
      return Promise.all(groups.map(async (g) => ({ seller: g.seller, ...(await c.order.quote(g.lines, SERVICE_FEE_IDR, feeFor(handoverType))) })));
    },
    /** S9. */
    async listMeetingPoints(session: string) {
      const user = await userOf(session);
      const out = [];
      for (const comm of await c.community.communityOf(user)) out.push(...(await c.order.listHandoverPoints(comm.id)));
      return out;
    },
    /** S10 (S11 dan S12 berjalan sebagai cascade). */
    async placeOrder(a: { session: string; handoverType: HandoverType; handoverPointId?: string; address?: string; note?: string; paymentMethod: string; paymentProvider?: string }) {
      const user = await userOf(a.session);
      const { lines, groups } = await cartGroups(user);
      const stock = new Map((await c.product.getMany(lines.map((l) => l.item))).map((p) => [p.id, p.stock]));
      requires(lines.every((l) => (stock.get(l.item) ?? 0) >= l.quantity), "CONFLICT", "Stok tidak cukup");
      const ids: string[] = [];
      if (a.paymentMethod !== "COD") for (const g of groups) requires(await c.paymentChannel.supports(g.seller, a.paymentMethod, a.paymentProvider ?? ""), "CONFLICT", "Penjual tidak menerima metode pembayaran ini");
      for (const g of groups) {
        ids.push(await c.order.place(user, g.seller, g.lines, a.handoverType, a.handoverPointId, a.address ?? "", a.note ?? "", a.paymentMethod, SERVICE_FEE_IDR, feeFor(a.handoverType), a.paymentProvider ?? ""));
      }
      return ids;
    },
    /** Metode pembayaran yang diterima semua penjual di keranjang (non-tunai). */
    async paymentOptions(session: string) {
      const { groups } = await cartGroups(await userOf(session));
      const out: Record<string, string[]> = {};
      for (const [m, providers] of Object.entries(CATALOG)) {
        const ok: string[] = [];
        for (const p of providers) { let all = true; for (const g of groups) if (!(await c.paymentChannel.supports(g.seller, m, p))) { all = false; break; } if (all) ok.push(p); }
        out[m] = ok;
      }
      return out;
    },
    /** S30: penjual melihat pendapatan dan rating produknya. */
    async sellerStats(session: string) {
      const user = await asRole(session, "SELLER");
      const products = await c.product.listBySeller(user);
      const ratings = await c.review.ratingSummary(products.map((p) => p.id));
      const total = Object.values(ratings).reduce((s, r) => s + r.count, 0);
      const weighted = Object.values(ratings).reduce((s, r) => s + r.avg * r.count, 0);
      return {
        ...(await c.order.sellerSummary(user)),
        rating: { avg: total ? Math.round((weighted / total) * 10) / 10 : 0, count: total },
        products: products.map((p) => ({ id: p.id, title: p.title, status: p.status, stock: p.stock, priceIdr: p.priceIdr, rating: ratings[p.id] ?? { avg: 0, count: 0 } })),
      };
    },
    /** S29. */
    async orderSummary(session: string, from: Date, to: Date) { await asRole(session, "ADMIN"); return c.order.summary(from, to); },
  };
}
