import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export interface ChatRow { id: string; buyer: string; seller: string; sender: string; body: string; readAt: Date | null; createdAt: Date }
export interface Conversation { buyer: string; seller: string; last: ChatRow; unread: number }

const MAX = 1000;

/** Chat pembeli-penjual. Percakapan = pasangan (pembeli, penjual). Pembeli yang memulai; penjual hanya membalas. */
export function createChat(opts: { table?: Table<ChatRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<ChatRow>();
  const now = opts.now ?? systemClock;
  const byTime = (a: ChatRow, b: ChatRow) => a.createdAt.getTime() - b.createdAt.getTime();
  const pair = async (buyer: string, seller: string) => (await t.all()).filter((m) => m.buyer === buyer && m.seller === seller).sort(byTime);
  return {
    async send(input: { buyer: string; seller: string; sender: string; body: string }) {
      const { buyer, seller, sender } = input;
      const body = input.body.trim();
      requires(buyer !== seller, "INVALID", "Tidak bisa chat dengan diri sendiri");
      requires(sender === buyer || sender === seller, "FORBIDDEN", "Bukan peserta percakapan");
      requires(body.length >= 1 && body.length <= MAX, "INVALID", `Pesan wajib diisi (maksimal ${MAX} karakter)`);
      if (sender === seller) requires((await pair(buyer, seller)).length > 0, "FORBIDDEN", "Penjual hanya bisa membalas chat dari pembeli");
      return t.insert({ id: newId(), buyer, seller, sender, body, readAt: null, createdAt: now() });
    },
    /** Pesan dalam satu percakapan, terlama dulu. */
    async thread(buyer: string, seller: string) { return pair(buyer, seller); },
    /** Tandai pesan dari lawan bicara sebagai terbaca oleh `user`. */
    async markRead(buyer: string, seller: string, user: string) {
      for (const m of await pair(buyer, seller)) if (m.sender !== user && !m.readAt) await t.update(m.id, { readAt: now() });
    },
    /** Daftar percakapan milik `user`, yang terbaru dulu. */
    async conversations(user: string, side: "buyer" | "seller"): Promise<Conversation[]> {
      const mine = (await t.all()).filter((m) => m[side] === user);
      const map = new Map<string, ChatRow[]>();
      for (const m of mine) { const k = side === "buyer" ? m.seller : m.buyer; map.set(k, [...(map.get(k) ?? []), m]); }
      return [...map.values()].map((ms) => {
        const s = ms.sort(byTime);
        return { buyer: s[0].buyer, seller: s[0].seller, last: s[s.length - 1], unread: s.filter((m) => m.sender !== user && !m.readAt).length };
      }).sort((a, b) => b.last.createdAt.getTime() - a.last.createdAt.getTime());
    },
    async unreadCount(user: string) { return (await t.all()).filter((m) => (m.buyer === user || m.seller === user) && m.sender !== user && !m.readAt).length; },
    async removeByUser(user: string) { for (const m of await t.all()) if (m.buyer === user || m.seller === user) await t.remove(m.id); },
  };
}
export type Chat = ReturnType<typeof createChat>;
