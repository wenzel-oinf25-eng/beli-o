"use client";
import { useEffect, useState } from "react";
import { useToast } from "@/components/ui";
import { api, ApiError, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";
import { CATALOG, METHOD_LABEL, type NonCash } from "@/lib/payment-catalog";

interface Ch { method: string; provider: string; accountName: string; accountNo: string }
const key = (m: string, p: string) => `${m}|${p}`;

/** Penjual memilih bank, dompet, dan paylater yang diterima. Tanpa pilihan: memakai bawaan platform (simulasi). */
export function PaymentChannelsTab() {
  const t = useT();
  const toast = useToast();
  const saved = useApi<Ch[]>("/api/seller/payment-channels");
  const [on, setOn] = useState<Record<string, Ch>>({});
  const [busy, setBusy] = useState(false);
  useEffect(() => { if (saved.data) setOn(Object.fromEntries(saved.data.map((c) => [key(c.method, c.provider), c]))); }, [saved.data]);
  const toggle = (m: string, p: string) => setOn((cur) => { const k = key(m, p); const n = { ...cur }; if (n[k]) delete n[k]; else n[k] = { method: m, provider: p, accountName: "", accountNo: "" }; return n; });
  const edit = (k: string, f: "accountName" | "accountNo", v: string) => setOn((cur) => ({ ...cur, [k]: { ...cur[k], [f]: v } }));
  async function save() {
    setBusy(true);
    try { await api("/api/seller/payment-channels", { method: "PUT", body: { channels: Object.values(on) } }); toast.show(t("Metode pembayaran disimpan")); saved.reload(); }
    catch (e) { toast.show(t(e instanceof ApiError ? e.message : "Gagal"), true); }
    finally { setBusy(false); }
  }
  return (
    <section aria-labelledby="h-pc">
      <h2 id="h-pc">{t("Metode pembayaran yang saya terima")}</h2>
      <p className="hint">{t("Tunai selalu tersedia untuk pengambilan di titik temu. Pilih bank, dompet, dan paylater yang Anda terima untuk pengiriman ke alamat. Jika tidak memilih apa pun, semua penyedia bawaan platform (simulasi) diterima.")}</p>
      <div className="pc-grid">
        {(Object.keys(CATALOG) as NonCash[]).map((m) => (
          <fieldset key={m} className="card pc-card">
            <legend><strong>{t(METHOD_LABEL[m])}</strong></legend>
            {CATALOG[m].map((p) => {
              const k = key(m, p);
              return (
                <div key={k} className="pc-item">
                  <label className="choice"><input type="checkbox" checked={!!on[k]} onChange={() => toggle(m, p)} />{p}</label>
                  {on[k] && m !== "PAYLATER_SIM" && (
                    <div className="pc-acc">
                      <input aria-label={`${p}: ${t("Nama pemilik")}`} placeholder={t("Nama pemilik")} value={on[k].accountName} maxLength={80} onChange={(e) => edit(k, "accountName", e.target.value)} />
                      <input aria-label={`${p}: ${t(m === "TRANSFER_SIM" ? "Nomor rekening" : "Nomor akun atau ID")}`} placeholder={t(m === "TRANSFER_SIM" ? "Nomor rekening" : "Nomor akun atau ID")} value={on[k].accountNo} maxLength={40} onChange={(e) => edit(k, "accountNo", e.target.value)} />
                    </div>
                  )}
                </div>
              );
            })}
          </fieldset>
        ))}
      </div>
      <button className="btn" disabled={busy} onClick={save}>{busy ? t("Menyimpan…") : t("Simpan metode pembayaran")}</button>
      {toast.node}
    </section>
  );
}
