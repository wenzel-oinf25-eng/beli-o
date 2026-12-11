"use client";
import { useEffect, useMemo, useState } from "react";
import { IncomeChart, monthLabel, type ChartPoint } from "@/components/income-chart";
import { Async, Field, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";
import { parseEvidence } from "@/lib/verification-form";
import { ProductsTab } from "./products-tab";
import { VerificationsTab, type V } from "./verifications-tab";

const iso = (d: Date) => d.toISOString().slice(0, 10);
export type AdminTab = "products" | "verifications" | "communities" | "promotions";

/** Dashboard admin: pola yang sama dengan dashboard penjual (kartu ringkasan, lalu tab). */
export function AdminDashboard({ initialTab = "products" }: { initialTab?: AdminTab }) {
  const t = useT();
  const toast = useToast();
  const [tab, setTab] = useState<AdminTab>(initialTab);
  const [from, setFrom] = useState(iso(new Date(Date.now() - 30 * 86_400_000)));
  const [to, setTo] = useState(iso(new Date()));
  const dateErr = from > to ? t("Tanggal mulai harus sebelum tanggal akhir.") : undefined;
  const report = useApi<{ orderCount: number; totalIdr: number; activeSellers: number }>(dateErr ? null : `/api/admin/reports/orders?from=${from}&to=${to}T23:59:59`);
  const [filter, setFilter] = useState("PENDING");
  const list = useApi<V[]>(`/api/admin/verifications?status=${filter}`);
  const pending = useApi<V[]>("/api/admin/verifications?status=PENDING");
  const approved = useApi<V[]>("/api/admin/verifications?status=APPROVED");

  // Nama toko diambil dari formulir verifikasi yang disetujui (pengajuan terbaru menang).
  const shopNames = useMemo(() => {
    const m: Record<string, string> = {};
    for (const v of [...(approved.data ?? [])].sort((a, b) => a.submittedAt.localeCompare(b.submittedAt))) {
      const ev = parseEvidence(v.evidenceUrl);
      if (ev.kind === "form" && ev.form.shopName) m[v.seller] = ev.form.shopName;
    }
    return m;
  }, [approved.data]);

  const refreshVerif = () => { pending.reload(); approved.reload(); };
  const pendingN = pending.data?.length ?? 0;
  const TABS: [AdminTab, string][] = [["products", t("Moderasi produk")], ["verifications", t("Verifikasi penjual")], ["communities", t("Komunitas")], ["promotions", t("Slot promosi")]];

  return (
    <>
      <h1>{t("Dashboard admin")}</h1>
      <section aria-labelledby="h-rep">
        <div className="row between" style={{ marginBottom: 0 }}>
          <h2 id="h-rep" className="sr-only">{t("Ringkasan pesanan")}</h2>
          <div className="filters" style={{ marginBottom: 12 }}>
            <Field id="from" label={t("Dari")} error={dateErr}><input id="from" type="date" value={from} onChange={(e) => setFrom(e.target.value)} aria-describedby={dateErr ? "from-err" : undefined} /></Field>
            <Field id="to" label={t("Sampai")}><input id="to" type="date" value={to} onChange={(e) => setTo(e.target.value)} /></Field>
          </div>
        </div>
        {!dateErr && (
          <Async s={report} skeleton={<Skeleton rows={1} h={96} />}>
            {(r) => (
              <div className="stats">
                <div className="stat s1"><span>{t("Nilai pesanan selesai")}</span><strong>{idr(r.totalIdr)}</strong><small>{t("Pada periode terpilih")}</small></div>
                <div className="stat s2"><span>{t("Jumlah pesanan")}</span><strong>{r.orderCount}</strong><small>{t("Pada periode terpilih")}</small></div>
                <div className="stat s3"><span>{t("Penjual aktif")}</span><strong>{r.activeSellers}</strong><small>{t("Pada periode terpilih")}</small></div>
                <div className="stat s4"><span>{t("Menunggu verifikasi")}</span><strong>{pending.loading && !pending.data ? "-" : pendingN}</strong><small>{t("Perlu diperiksa admin")}</small></div>
              </div>
            )}
          </Async>
        )}
      </section>

      <AdminIncome />

      <div className="tabs" role="tablist" aria-label={t("Data admin")} style={{ marginTop: 24 }}>
        {TABS.map(([k, label]) => (
          <button key={k} role="tab" id={`at-${k}`} aria-selected={tab === k} aria-controls={`ap-${k}`} onClick={() => setTab(k)}>
            {label}
            {k === "verifications" && pendingN > 0 && <><span className="count" aria-hidden="true">{pendingN > 9 ? "9+" : pendingN}</span><span className="sr-only">, {t("{n} baru", { n: pendingN })}</span></>}
          </button>
        ))}
      </div>
      <div role="tabpanel" id={`ap-${tab}`} aria-labelledby={`at-${tab}`}>
        {tab === "products" && <ProductsTab shopNames={shopNames} toast={toast.show} />}
        {tab === "verifications" && <VerificationsTab list={list} filter={filter} setFilter={setFilter} toast={toast.show} onChanged={refreshVerif} />}
        {tab === "communities" && <CommunityForm toast={toast.show} />}
        {tab === "promotions" && <PromotionSettings toast={toast.show} />}
      </div>
      {toast.node}
    </>
  );
}

/** Nilai pesanan selesai per bulan (6 bulan), dari endpoint laporan yang sudah ada. */
function AdminIncome() {
  const t = useT();
  const [pts, setPts] = useState<ChartPoint[]>();
  const [err, setErr] = useState(false);
  useEffect(() => {
    let live = true;
    const now = new Date();
    const ms = Array.from({ length: 6 }, (_, i) => new Date(now.getFullYear(), now.getMonth() - (5 - i), 1));
    Promise.all(ms.map((m) => {
      const end = new Date(m.getFullYear(), m.getMonth() + 1, 0);
      const d = (x: Date) => `${x.getFullYear()}-${String(x.getMonth() + 1).padStart(2, "0")}-${String(x.getDate()).padStart(2, "0")}`;
      return api<{ totalIdr: number }>(`/api/admin/reports/orders?from=${d(m)}&to=${d(end)}T23:59:59`).then((r) => ({ label: monthLabel(m), value: r.totalIdr }));
    })).then((p) => live && setPts(p)).catch(() => live && setErr(true));
    return () => { live = false; };
  }, []);
  return (
    <section aria-labelledby="h-ainc" style={{ marginTop: 16 }}>
      <h2 id="h-ainc" className="sr-only">{t("Grafik pemasukan")}</h2>
      {err ? <div className="state error" role="alert"><p>{t("Gagal memuat")}</p></div> : !pts ? <div className="skeleton" style={{ height: 260 }} role="status" aria-label={t("Memuat")} /> : <IncomeChart title={t("Nilai pesanan selesai 6 bulan terakhir")} series={t("Nilai pesanan selesai")} points={pts} />}
    </section>
  );
}

function PromotionSettings({ toast }: { toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const setting = useApi<{ totalSlots: number; smallSellerSharePercent: number }>("/api/admin/promotion-settings");
  const [share, setShare] = useState<string>();
  const [slots, setSlots] = useState<string>();
  async function save(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api("/api/admin/promotion-settings", { method: "PATCH", body: { smallSellerSharePercent: Number(share ?? setting.data?.smallSellerSharePercent), totalSlots: Number(slots ?? setting.data?.totalSlots) } });
      toast(t("Pengaturan promosi disimpan")); setting.reload();
    } catch (er) { toast(t(er instanceof ApiError ? "Nilai di luar rentang yang diizinkan." : "Gagal"), true); }
  }
  return (
    <section className="card" aria-labelledby="h-set">
      <h2 id="h-set">{t("Slot promosi")}</h2>
      <p className="muted">{t("Promosi aktif otomatis saat diajukan penjual. Admin hanya mengatur jumlah slot dan porsi untuk penjual kecil.")}</p>
      <Async s={setting} skeleton={<Skeleton rows={1} h={60} />}>
        {(s) => (
          <form onSubmit={save} className="filters">
            <Field id="sl" label={t("Total slot")}><input id="sl" type="number" min={0} value={slots ?? s.totalSlots} onChange={(e) => setSlots(e.target.value)} /></Field>
            <Field id="sh" label={t("Porsi penjual kecil (%)")}><input id="sh" type="number" min={0} max={100} value={share ?? s.smallSellerSharePercent} onChange={(e) => setShare(e.target.value)} /></Field>
            <button className="btn">{t("Simpan")}</button>
          </form>
        )}
      </Async>
    </section>
  );
}

function CommunityForm({ toast }: { toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const [name, setName] = useState(""); const [loc, setLoc] = useState(""); const [domains, setDomains] = useState("");
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api("/api/admin/communities", { method: "POST", body: { name, location: loc, emailDomains: domains.split(",").map((d) => d.trim()).filter(Boolean) } });
      toast(t("Komunitas dibuat")); setName(""); setLoc(""); setDomains("");
    } catch (er) { toast(t(er instanceof ApiError ? (er.status === 409 ? "Nama atau domain sudah dipakai." : er.message) : "Gagal"), true); }
  }
  return (
    <section className="card" aria-labelledby="h-c">
      <h2 id="h-c">{t("Buat komunitas")}</h2>
      <form onSubmit={submit} className="filters">
        <Field id="cn" label={t("Nama")}><input id="cn" value={name} onChange={(e) => setName(e.target.value)} required /></Field>
        <Field id="cl" label={t("Lokasi")}><input id="cl" value={loc} onChange={(e) => setLoc(e.target.value)} required /></Field>
        <Field id="cd" label={t("Domain email")} hint={t("Pisahkan dengan koma, contoh: kampus.ac.id")}><input id="cd" value={domains} onChange={(e) => setDomains(e.target.value)} aria-describedby="cd-hint" /></Field>
        <button className="btn">{t("Buat")}</button>
      </form>
    </section>
  );
}
