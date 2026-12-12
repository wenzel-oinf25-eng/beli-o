import { requires } from "@/lib/errors";
import { validProvider } from "@/lib/payment-catalog";
import { type Clock, MemoryTable, newId, type Table } from "@/lib/table";

export interface PaymentChannelRow { id: string; seller: string; method: string; provider: string; accountName: string; accountNo: string }
export interface ChannelInput { method: string; provider: string; accountName?: string; accountNo?: string }

/** Kanal pembayaran yang diterima tiap penjual (transfer bank, QRIS, paylater). Penjual tanpa kanal memakai bawaan platform (simulasi). */
export function createPaymentChannel(opts: { table?: Table<PaymentChannelRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<PaymentChannelRow>();
  const mine = async (seller: string) => (await t.all()).filter((c) => c.seller === seller);
  return {
    async listBySeller(seller: string) { return mine(seller); },
    /** Mengganti seluruh kanal penjual. */
    async replace(seller: string, channels: ChannelInput[]) {
      const seen = new Set<string>();
      for (const c of channels) {
        requires(validProvider(c.method, c.provider), "INVALID", "Metode atau penyedia pembayaran tidak dikenal");
        const k = `${c.method}|${c.provider}`;
        requires(!seen.has(k), "INVALID", "Kanal pembayaran ganda");
        seen.add(k);
        requires((c.accountName ?? "").length <= 80 && (c.accountNo ?? "").length <= 40, "INVALID", "Nama atau nomor rekening terlalu panjang");
        requires(/^[0-9A-Za-z .\-+]*$/.test(c.accountNo ?? ""), "INVALID", "Nomor rekening tidak valid");
      }
      for (const old of await mine(seller)) await t.remove(old.id);
      for (const c of channels) await t.insert({ id: newId(), seller, method: c.method, provider: c.provider, accountName: (c.accountName ?? "").trim(), accountNo: (c.accountNo ?? "").trim() });
    },
    /** Penjual tanpa kanal sama sekali menerima semua (bawaan); jika punya kanal, hanya yang terdaftar. */
    async supports(seller: string, method: string, provider: string) {
      const cs = await mine(seller);
      return cs.length === 0 || cs.some((c) => c.method === method && c.provider === provider);
    },
    async removeBySeller(seller: string) { for (const c of await mine(seller)) await t.remove(c.id); },
  };
}
export type PaymentChannel = ReturnType<typeof createPaymentChannel>;
