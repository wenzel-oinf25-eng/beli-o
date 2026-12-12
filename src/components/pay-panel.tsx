"use client";
import { useEffect, useState } from "react";
import { idr, useApi } from "@/lib/client-api";
import { SafeImage } from "./safe-image";
import { useT } from "@/lib/i18n";

/** Petunjuk pembayaran SIMULASI: kode QR berisi teks demo, bukan kode QRIS sungguhan. Tidak ada uang yang berpindah. */
export function PayPanel({ orderId, totalIdr, method, provider = "", seller = "" }: { orderId: string; totalIdr: number; method: "TRANSFER_SIM" | "QRIS_SIM" | "PAYLATER_SIM"; provider?: string; seller?: string }) {
  const t = useT();
  const ch = useApi<{ method: string; provider: string; accountName: string; accountNo: string }[]>(seller ? `/api/sellers/${seller}/payment-channels` : null);
  const acc = ch.data?.find((c) => c.method === method && c.provider === provider);
  const [src, setSrc] = useState<string>();
  useEffect(() => {
    if (method !== "QRIS_SIM") return;
    let live = true;
    import("qrcode").then((q) => q.toDataURL(`BELIO-SIMULASI|${orderId}|${totalIdr}`, { margin: 1, width: 224 })).then((u) => { if (live) setSrc(u); }, () => undefined);
    return () => { live = false; };
  }, [method, orderId, totalIdr]);
  return (
    <div className="pay-panel">
      <p className="pay-sim"><strong>{t("SIMULASI")}</strong> {t("Tidak ada uang yang berpindah. Ini hanya untuk demo.")}</p>
      {method === "PAYLATER_SIM" ? (
        <div className="pay-qr"><div>
          <p style={{ margin: 0 }}>{t("Selesaikan lewat aplikasi {name}, lalu tekan tombol di bawah.", { name: provider || "Paylater" })}</p>
          <p className="pay-amount">{idr(totalIdr)}</p>
        </div></div>
      ) : method === "QRIS_SIM" ? (
        <div className="pay-qr">
          <div className="qr-box">{src ? <SafeImage src={src} width={224} height={224} alt={t("Kode QR pembayaran simulasi untuk pesanan {id}", { id: orderId.slice(0, 8) })} /> : <span className="hint">{t("Membuat kode QR…")}</span>}</div>
          <div>
            <p style={{ margin: 0 }}>{t("Pindai dengan {name}, lalu tekan tombol di bawah.", { name: provider || "QRIS" })}</p>
            {acc?.accountName && <p style={{ margin: "4px 0 0" }}>{t("a.n.")} {acc.accountName}</p>}
            <p className="pay-amount">{idr(totalIdr)}</p>
          </div>
        </div>
      ) : (
        <div className="pay-qr">
          <div>
            <p style={{ margin: 0 }}>{t("Transfer ke rekening {name}", { name: provider || "demo" })}</p>
            <p className="pay-amount">{provider || "Bank Demo"} {acc?.accountNo || "1234 5678 90"}</p>
            <p style={{ margin: 0 }}>{t("a.n.")} {acc?.accountName || t("Beli-O (simulasi)")} · {idr(totalIdr)}</p>
          </div>
        </div>
      )}
    </div>
  );
}
