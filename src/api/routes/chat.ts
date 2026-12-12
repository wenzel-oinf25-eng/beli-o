import { z } from "zod";
import { requires } from "@/lib/errors";
import { type App, defineRoute } from "../core";
import { BUYER, SELLER, created, ok } from "./_shared";

const PARTY = [...BUYER, ...SELLER];

/** Chat pembeli-penjual. Nomor mengikuti docs/api-table.md. */
export const chatRoutes = {
  /** 63 */ listConversations: defineRoute({
    roles: PARTY,
    async run({ app, user }) {
      const side = (await app.concepts.authentication.getRole(user)) === "SELLER" ? "seller" : "buyer";
      const items = await Promise.all((await app.concepts.chat.conversations(user, side)).map(async (c) => {
        const other = side === "buyer" ? c.seller : c.buyer;
        const p = await app.concepts.authentication.profile(other).catch(() => null);
        return { with: other, name: p?.name ?? "Pengguna", last: { body: c.last.body, mine: c.last.sender === user, createdAt: c.last.createdAt }, unread: c.unread };
      }));
      return ok({ items, unread: await app.concepts.chat.unreadCount(user) });
    },
  }),
  /** 64 */ getThread: defineRoute({
    roles: PARTY,
    async run({ app, user, params }) {
      const { buyer, seller, other } = await pairOf(app, user, params.id);
      await app.concepts.chat.markRead(buyer, seller, user);
      const msgs = await app.concepts.chat.thread(buyer, seller);
      return ok({ with: { id: other.id, name: other.name }, items: msgs.map((m) => ({ id: m.id, body: m.body, mine: m.sender === user, createdAt: m.createdAt })) });
    },
  }),
  /** 65 */ sendChat: defineRoute({
    roles: PARTY,
    body: z.object({ body: z.string().trim().min(1).max(1000) }),
    rateLimit: { limit: 30, windowMs: 60_000 },
    async run({ app, user, params, body }) {
      const { buyer, seller } = await pairOf(app, user, params.id);
      const m = await app.concepts.chat.send({ buyer, seller, sender: user, body: body.body });
      return created({ id: m.id });
    },
  }),
  /** 66 */ chatUnread: defineRoute({ roles: PARTY, async run({ app, user }) { return ok({ unread: await app.concepts.chat.unreadCount(user) }); } }),
};

/** Tentukan sisi pembeli/penjual dari peran pengguna; lawan bicara harus berperan kebalikannya. */
async function pairOf(app: App, user: string, otherId: string) {
  const me = await app.concepts.authentication.profile(user);
  const other = await app.concepts.authentication.profile(otherId).catch(() => null);
  requires(other !== null, "NOT_FOUND", "Pengguna tidak ada");
  requires(other.role !== me.role && (other.role === "BUYER" || other.role === "SELLER"), "INVALID", "Chat hanya antara pembeli dan penjual");
  return me.role === "BUYER" ? { buyer: me.id, seller: other.id, other } : { buyer: other.id, seller: me.id, other };
}
