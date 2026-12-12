/** Daftar penyedia pembayaran (simulasi). Dipakai server (validasi) dan UI (pilihan). */
export type NonCash = "TRANSFER_SIM" | "QRIS_SIM" | "PAYLATER_SIM";
export const CATALOG: Record<NonCash, string[]> = {
  TRANSFER_SIM: ["BCA", "BRI", "BNI", "Mandiri"],
  QRIS_SIM: ["BCA", "DANA", "GoPay", "OVO"],
  PAYLATER_SIM: ["Shopee PayLater", "GoPay Later", "Kredivo"],
};
export const METHOD_LABEL: Record<string, string> = { COD: "Tunai (bayar di tempat)", TRANSFER_SIM: "Transfer bank", QRIS_SIM: "QRIS", PAYLATER_SIM: "Paylater" };
export const isNonCash = (m: string): m is NonCash => m in CATALOG;
export const validProvider = (m: string, p: string) => isNonCash(m) && CATALOG[m].includes(p);
