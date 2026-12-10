import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export type VStatus = "PENDING" | "APPROVED" | "REJECTED";
export interface VerificationRow {
  id: string; seller: string; status: VStatus; evidenceUrl: string;
  reviewedBy?: string; rejectionReason?: string; submittedAt: Date; reviewedAt?: Date;
}

export function createSellerVerification(opts: { table?: Table<VerificationRow>; now?: Clock } = {}) {
  const t = opts.table ?? new MemoryTable<VerificationRow>();
  const now = opts.now ?? systemClock;
  const pending = async (id: string) => {
    const v = await t.get(id);
    requires(v, "NOT_FOUND", "Pengajuan tidak ada");
    requires(v.status === "PENDING", "CONFLICT", "Pengajuan bukan PENDING");
    return v;
  };
  const latest = async (seller: string) =>
    (await t.all()).filter((v) => v.seller === seller).sort((a, b) => a.submittedAt.getTime() - b.submittedAt.getTime()).at(-1);
  return {
    async submit(seller: string, evidenceUrl: string) {
      requires(evidenceUrl.trim() !== "", "INVALID", "Bukti tidak boleh kosong");
      requires(!(await t.all()).some((v) => v.seller === seller && (v.status === "PENDING" || v.status === "APPROVED")), "CONFLICT", "Sudah ada pengajuan PENDING atau APPROVED");
      return (await t.insert({ id: newId(), seller, status: "PENDING", evidenceUrl, submittedAt: now() })).id;
    },
    async approve(verificationId: string, reviewer: string) {
      await pending(verificationId);
      await t.update(verificationId, { status: "APPROVED", reviewedBy: reviewer, reviewedAt: now() });
    },
    async reject(verificationId: string, reviewer: string, reason: string) {
      await pending(verificationId);
      requires(reason.trim() !== "", "INVALID", "Alasan tidak boleh kosong");
      await t.update(verificationId, { status: "REJECTED", rejectionReason: reason, reviewedBy: reviewer, reviewedAt: now() });
    },
    async status(seller: string): Promise<VStatus | "UNVERIFIED"> { return (await latest(seller))?.status ?? "UNVERIFIED"; },
    async list(statusFilter?: string) {
      return (await t.all()).filter((v) => !statusFilter || v.status === statusFilter);
    },
    async approvedSellers(sellers: string[]) {
      const out: string[] = [];
      for (const s of sellers) if ((await latest(s))?.status === "APPROVED") out.push(s);
      return out;
    },
  };
}
export type SellerVerification = ReturnType<typeof createSellerVerification>;
