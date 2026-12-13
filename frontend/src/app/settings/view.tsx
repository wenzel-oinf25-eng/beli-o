"use client";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Async, Confirm, Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";
import { clearNotifs } from "@/lib/notif-store";

interface Pref { personalizationEnabled: boolean; promoNotificationFrequency: "OFF" | "WEEKLY" | "EVERY_PROMO" }
interface Community { id: string; name: string; location: string }

export function SettingsView({ role }: { role: "BUYER" | "SELLER" }) {
  const t = useT();
  const router = useRouter();
  const pref = useApi<Pref>("/preferences");
  const comm = useApi<Community[]>("/communities/me");
  const toast = useToast();
  const [del, setDel] = useState(false);
  const [pw, setPw] = useState("");
  const [pwErr, setPwErr] = useState<string>();
  const patch = async (body: Partial<Pref>) => {
    try { await api("/preferences", { method: "PATCH", body }); pref.reload(); toast.show(t("Pengaturan disimpan")); } catch { toast.show(t("Gagal menyimpan"), true); }
  };
  async function remove() {
    try { await api("/account", { method: "DELETE", body: { password: pw } }); clearNotifs();
      await api("/auth/logout", { method: "POST" }); router.push("/"); router.refresh(); }
    catch (e) { setPwErr(t(e instanceof ApiError ? (e.status === 409 ? "Masih ada pesanan aktif. Selesaikan atau batalkan dulu." : "Password salah.") : "Gagal menghapus akun")); }
  }
  return (
    <>
      <h1>{t("Pengaturan dan preferensi")}</h1>
      {role === "BUYER" && <section className="pref-panel" aria-labelledby="h-pref">
        <h2 id="h-pref" className="sr-only">{t("Preferensi")}</h2>
        {role === "BUYER" && (
          <Async s={pref} skeleton={<Skeleton rows={2} h={44} />}>
            {(p) => (
              <>
                <div className="pref-row">
                  <div><label htmlFor="pers">{t("Rekomendasi personal berdasarkan riwayat belanja")}</label><span className="pref-hint">{t("Rekomendasi memakai riwayat belanja Anda dan hanya aktif jika Anda setuju. Anda bisa mematikannya kapan saja.")}</span></div>
                  <input id="pers" className="switch" type="checkbox" role="switch" checked={p.personalizationEnabled} onChange={(e) => patch({ personalizationEnabled: e.target.checked })} />
                </div>
                <div className="pref-row">
                  <label htmlFor="freq">{t("Notifikasi promo")}</label>
                  <select id="freq" value={p.promoNotificationFrequency} onChange={(e) => patch({ promoNotificationFrequency: e.target.value as Pref["promoNotificationFrequency"] })}>
                    <option value="OFF">{t("Mati")}</option><option value="WEEKLY">{t("Mingguan")}</option><option value="EVERY_PROMO">{t("Setiap ada promo")}</option></select>
                </div>
              </>
            )}
          </Async>
        )}
      </section>}
      <p className="hint" style={{ margin: "0 0 16px" }}>{t("Tema dan bahasa diatur lewat tombol di bilah navigasi atas.")}</p>
      <section className="card" aria-labelledby="h-com">
        <h2 id="h-com">{t("Komunitas saya")}</h2>
        <p className="muted">{t("Komunitas ditentukan dari domain email kampus Anda. Hanya domainnya yang dipakai.")}</p>
        <Async s={comm} skeleton={<Skeleton rows={1} h={44} />} empty={(c) => (c.length === 0 ? <p>{t("Anda belum tergabung di komunitas mana pun.")}</p> : null)}>
          {(c) => <ul style={{ listStyle: "none", padding: 0 }}>{c.map((x) => (
            <li key={x.id} className="row between" style={{ padding: "8px 0" }}><span><span className="badge community">{t("Komunitas")}</span> {x.name} <span className="muted">({x.location})</span></span>
              <button className="btn small secondary" onClick={async () => { await api(`/communities/${x.id}/leave`, { method: "POST" }); comm.reload(); toast.show(t("Anda keluar dari komunitas")); }}>{t("Tinggalkan")}<span className="sr-only"> {t("dari {name}", { name: x.name })}</span></button></li>
          ))}</ul>}
        </Async>
      </section>
      <section className="card" aria-labelledby="h-del">
        <h2 id="h-del">{t("Hapus akun")}</h2>
        <p className="muted">{t("Data pribadi dan keranjang dihapus, riwayat pesanan dianonimkan. Tindakan ini tidak bisa dibatalkan.")}</p>
        <button className="btn danger" onClick={() => { setPw(""); setPwErr(undefined); setDel(true); }}>{t("Hapus akun saya")}</button>
      </section>
      <button className="btn logout" onClick={async () => { clearNotifs(); try { await api("/auth/logout", { method: "POST" }); } catch { /* sesi sudah berakhir */ } router.push("/"); router.refresh(); }}>{t("Keluar")}</button>
      <Confirm open={del} title={t("Hapus akun?")} confirmLabel={t("Hapus permanen")} danger onConfirm={remove} onCancel={() => setDel(false)}>
        <Field id="del-pw" label={t("Masukkan password untuk konfirmasi")} error={pwErr}><input id="del-pw" type="password" value={pw} onChange={(e) => setPw(e.target.value)} autoComplete="current-password" aria-describedby={pwErr ? "del-pw-err" : undefined} /></Field>
      </Confirm>
      {toast.node}
    </>
  );
}
