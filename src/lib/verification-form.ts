/**
 * Berkas pengajuan verifikasi penjual.
 *
 * Backend hanya menyimpan satu kolom teks `evidenceUrl`, dan skema database tidak diubah.
 * Jadi isi formulir dikemas sebagai JSON berawalan penanda, lalu dibongkar lagi di sisi admin.
 * Pengajuan lama yang isinya cuma tautan biasa tetap terbaca (lihat `parseEvidence`).
 */
export const EVIDENCE_PREFIX = "belio-verif:v1:";

export interface VerificationForm {
  shopName: string;
  ownerName: string;
  nik: string;
  ktpUrl: string;
  shopPhotoUrl: string;
  whatsapp: string;
  category: string;
  shopDesc: string;
  reason: string;
  /** Rating toko saat mengajukan (cuplikan otomatis dari data toko, bukan isian penjual). */
  rating: { avg: number; count: number };
}

export type ParsedEvidence = { kind: "form"; form: VerificationForm } | { kind: "link"; url: string };

export function encodeEvidence(f: VerificationForm): string {
  return EVIDENCE_PREFIX + JSON.stringify(f);
}

const str = (v: unknown) => (typeof v === "string" ? v : "");

export function parseEvidence(raw: string): ParsedEvidence {
  if (!raw.startsWith(EVIDENCE_PREFIX)) return { kind: "link", url: raw };
  try {
    const j = JSON.parse(raw.slice(EVIDENCE_PREFIX.length)) as Record<string, unknown>;
    const r = (j.rating ?? {}) as Record<string, unknown>;
    return {
      kind: "form",
      form: {
        shopName: str(j.shopName), ownerName: str(j.ownerName), nik: str(j.nik), ktpUrl: str(j.ktpUrl), shopPhotoUrl: str(j.shopPhotoUrl),
        whatsapp: str(j.whatsapp), category: str(j.category), shopDesc: str(j.shopDesc), reason: str(j.reason),
        rating: { avg: Number(r.avg) || 0, count: Number(r.count) || 0 },
      },
    };
  } catch {
    return { kind: "link", url: raw };
  }
}

/** Hanya tautan http(s) yang boleh dijadikan href/gambar. */
export const isHttpUrl = (u: string) => /^https?:\/\//i.test(u);
