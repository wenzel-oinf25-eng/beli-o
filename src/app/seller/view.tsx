"use client";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { Async, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { PaymentBadge } from "@/app/orders/view";
import { markAllNotifsRead, orderBadge, useNotifs } from "@/lib/notif-store";
import { Stars } from "@/components/stars";
import { ReviewCard } from "@/components/reviews";
import { dayLabel, IncomeChart, monthLabel, type ChartPoint } from "@/components/income-chart";
import { api, ApiError, idr, STATUS_LABEL, useApi } from "@/lib/client-api";
import { VerificationRequestForm } from "./verification-form";
import { useT } from "@/lib/i18n";
import { todoCount } from "@/lib/badges";
import { PaymentChannelsTab } from "./payment-channels";

interface P { id: string; title: string; priceIdr: number; stock: number; status: string }
interface O { id: string; buyer: string; status: string; totalIdr: number; placedAt: string; paymentMethod: "COD" | "TRANSFER_SIM" | "QRIS_SIM" | "PAYLATER_SIM"; paymentProvider?: string; paymentStatus: "UNPAID" | "REPORTED" | "CONFIRMED" }

interface Stats { completedOrders: number; earnedIdr: number; last30DaysIdr: number; openOrders: number; pendingIdr: number; rating: { avg: number; count: number }; products: { id: string; title: string; rating: { avg: number; count: number } }[] }

interface SellerReview { id: string; productTitle: string; rating: number; comment: string; reply: string; createdAt: string }

function ReviewItem({ r, onDone }: { r: SellerReview; onDone: () => void }) {
  const t = useT();
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [text, setText] = useState(r.reply);
  async function send(e: React.FormEvent) {
    e.preventDefault();
    try { await api(`/api/reviews/${r.id}/reply`, { method: "POST", body: { text } }); toast.show("Balasan terkirim"); setOpen(false); onDone(); }
    catch (er) { toast.show(er instanceof ApiError ? er.message : "Gagal", true); }
  }
  return (
    <>
      <ReviewCard r={{ id: r.id, rating: r.rating, comment: r.comment, reply: open ? "" : r.reply, createdAt: r.createdAt }} sub={r.productTitle} extra={
        <>
          {open ? (
            <form onSubmit={send}>
              <Field id={`rp-${r.id}`} label={t("Balasan untuk pembeli")} hint={t("Maksimal 500 karakter.")}><textarea id={`rp-${r.id}`} rows={3} maxLength={500} value={text} onChange={(e) => setText(e.target.value)} /></Field>
              <div className="row"><button className="btn small">{t("Kirim balasan")}</button><button type="button" className="btn small secondary" onClick={() => setOpen(false)}>{t("Batal")}</button></div>
            </form>
          ) : <button className="btn small secondary" onClick={() => setOpen(true)}>{r.reply ? t("Ubah balasan") : t("Balas")}</button>}
          {toast.node}
        </>
      } />
    </>
  );
}


type Range = "30d" | "6m";
function SellerIncome() {
  const t = useT();
  const [range, setRange] = useState<Range>("30d");
  const [rows, setRows] = useState<{ placedAt: string; subtotalIdr?: number; totalIdr: number }[]>();
  const [err, setErr] = useState(false);
  useEffect(() => {
    let live = true;
    (async () => {
      try {
        const all: { placedAt: string; subtotalIdr?: number; totalIdr: number }[] = [];
        for (let page = 1; page <= 10; page++) {
          const r = await api<{ items: typeof all }>(`/api/orders?status=RECEIVED&page=${page}&pageSize=50`);
          all.push(...r.items);
          if (r.items.length < 50) break;
        }
        if (live) setRows(all);
      } catch { if (live) setErr(true); }
    })();
    return () => { live = false; };
  }, []);
  const points = useMemo<ChartPoint[]>(() => {
    const now = new Date();
    const val = (o: { subtotalIdr?: number; totalIdr: number }) => o.subtotalIdr ?? o.totalIdr;
    if (range === "30d") {
      const days = Array.from({ length: 30 }, (_, i) => { const d = new Date(now); d.setHours(0, 0, 0, 0); d.setDate(d.getDate() - (29 - i)); return d; });
      return days.map((d) => ({ label: dayLabel(d), value: (rows ?? []).filter((o) => new Date(o.placedAt).toDateString() === d.toDateString()).reduce((a, o) => a + val(o), 0) }));
    }
    const months = Array.from({ length: 6 }, (_, i) => new Date(now.getFullYear(), now.getMonth() - (5 - i), 1));
    return months.map((m) => ({ label: monthLabel(m), value: (rows ?? []).filter((o) => { const d = new Date(o.placedAt); return d.getFullYear() === m.getFullYear() && d.getMonth() === m.getMonth(); }).reduce((a, o) => a + val(o), 0) }));
  }, [rows, range]);
  return (
    <section aria-labelledby="h-inc" style={{ marginTop: 16 }}>
      <div className="row between"><h2 id="h-inc" style={{ fontSize: 20, margin: 0 }}>{t("Grafik pemasukan")}</h2>
        <div className="range" role="group" aria-label={t("Rentang waktu")}>
          <button aria-pressed={range === "30d"} onClick={() => setRange("30d")}>{t("30 hari")}</button>
          <button aria-pressed={range === "6m"} onClick={() => setRange("6m")}>{t("6 bulan")}</button>
        </div>
      </div>
      {err ? <div className="state error" role="alert"><p>{t("Gagal memuat")}</p></div> : !rows ? <div className="skeleton" style={{ height: 260 }} role="status" aria-label={t("Memuat")} /> : (
        <IncomeChart title={range === "30d" ? t("Pemasukan 30 hari terakhir") : t("Pemasukan 6 bulan terakhir")} series={t("Pemasukan")} points={points} />
      )}
    </section>
  );
}

type SellerOrder = { id: string; buyer: string; status: string; paymentStatus: string };
/** Satu langkah berikutnya yang menonjol; chat dan batalkan jadi tindakan sekunder di baris bawah. */
function OrderActions({ o, run, reload }: { o: SellerOrder; run: (fn: () => Promise<unknown>, ok: string, reload: () => void) => void; reload: () => void }) {
  const t = useT();
  const post = (path: string, ok: string) => run(() => api(`/api/orders/${o.id}/${path}`, { method: "POST" }), ok, reload);
  const live = o.status !== "CANCELLED";
  const step = live && o.paymentStatus === "REPORTED" ? { label: "Konfirmasi pembayaran", go: () => post("payment/confirm", "Pembayaran dikonfirmasi") }
    : o.status === "PENDING" ? { label: "Terima", go: () => post("accept", "Pesanan diterima") }
    : o.status === "ACCEPTED" ? { label: "Siap diambil", go: () => post("ready", "Pesanan siap diambil") } : null;
  const cancellable = o.status === "PENDING" || o.status === "ACCEPTED";
  return (
    <div className="act">
      {step ? <button className="btn small act-main" onClick={step.go}>{t(step.label)}</button> : <span className="hint">{t(o.status === "CANCELLED" ? "Dibatalkan" : o.status === "READY" ? "Menunggu pembeli" : "Selesai")}</span>}
      <div className="act-sub">
        <Link className="btn small secondary" href={`/chat?to=${o.buyer}`}>{t("Chat pembeli")}</Link>
        {cancellable && <button className="btn small ghost-danger" onClick={() => post("cancel", "Pesanan dibatalkan")}>{t("Batalkan")}</button>}
      </div>
    </div>
  );
}

export function SellerDashboard() {
  const t = useT();
  const stats = useApi<Stats>("/api/seller/stats");
  const [tab, setTab] = useState<"products" | "orders" | "reviews" | "payments">("products");
  const unseen = orderBadge("SELLER", useNotifs().items);
  useEffect(() => { if (tab === "orders" && unseen > 0) void markAllNotifsRead(); }, [tab, unseen]);
  const reviews = useApi<SellerReview[]>("/api/seller/reviews");
  const ver = useApi<{ status: string }>("/api/verifications/me");
  const products = useApi<P[]>("/api/seller/products");
  const orders = useApi<{ items: O[] }>("/api/orders?pageSize=50");
  const fresh = todoCount("SELLER", orders.data?.items ?? []);
  const [showForm, setShowForm] = useState(false);
  const toast = useToast();
  const run = async (fn: () => Promise<unknown>, ok: string, reload: () => void) => {
    try { await fn(); toast.show(t(ok)); reload(); } catch (e) { toast.show(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  };
  return (
    <>
      <div className="row between"><h1>{t("Dashboard penjual")}</h1><Link className="btn" href="/seller/products/new">{t("+ Tambah produk")}</Link></div>
      <Async s={stats} skeleton={<Skeleton rows={1} h={96} />}>
        {(s) => (
          <section aria-label={t("Ringkasan penghasilan")} className="stats">
            <div className="stat s1"><span>{t("Total penghasilan")}</span><strong>{idr(s.earnedIdr)}</strong><small>{t("{n} pesanan selesai", { n: s.completedOrders })}</small></div>
            <div className="stat s2"><span>{t("30 hari terakhir")}</span><strong>{idr(s.last30DaysIdr)}</strong><small>{t("Biaya layanan tidak dihitung")}</small></div>
            <div className="stat s3"><span>{t("Menunggu selesai")}</span><strong>{idr(s.pendingIdr)}</strong><small>{t("{n} pesanan berjalan", { n: s.openOrders })}</small></div>
            <div className="stat s4"><span>{t("Rating toko")}</span><strong>{s.rating.count ? s.rating.avg.toFixed(1) : "-"}</strong><small><Stars value={s.rating.avg} count={s.rating.count} size={14} /></small></div>
          </section>
        )}
      </Async>
      <SellerIncome />
      {!ver.loading && !stats.loading && (<>
      <section className="card" aria-labelledby="h-ver" style={{ marginTop: 16 }}>
        <div className="row between">
          <div>
            <h2 id="h-ver" style={{ fontSize: 20 }}>{t("Status verifikasi")}</h2>
            <Async s={ver} skeleton={<Skeleton rows={1} h={24} />}>
              {(v) => (
                <p style={{ margin: 0 }}>
                  {v.status === "APPROVED" ? <span className="badge verified">✓ {t("Terverifikasi")}</span> : <span className={`badge ${v.status === "REJECTED" ? "bad" : "status"}`}>{t(STATUS_LABEL[v.status])}</span>}
                  {v.status === "UNVERIFIED" && <span className="muted"> {t("Penjual terverifikasi mendapat badge di katalog.")}</span>}
                  {v.status === "PENDING" && <span className="muted"> {t("Admin sedang memeriksa berkas Anda.")}</span>}
                  {v.status === "REJECTED" && <span className="muted"> {t("Anda bisa mengajukan ulang dengan berkas yang lebih lengkap.")}</span>}
                </p>
              )}
            </Async>
          </div>
          {(ver.data?.status === "UNVERIFIED" || ver.data?.status === "REJECTED") && !showForm && <button className="btn secondary" onClick={() => setShowForm(true)}>{t("Ajukan verifikasi")}</button>}
        </div>
        {showForm && (
          <div style={{ marginTop: 16 }}>
            <VerificationRequestForm rating={stats.data?.rating ?? { avg: 0, count: 0 }} onCancel={() => setShowForm(false)}
              onDone={() => { toast.show(t("Pengajuan dikirim")); setShowForm(false); ver.reload(); }} />
          </div>
        )}
      </section>

      <div className="tabs" role="tablist" aria-label={t("Data penjual")} style={{ marginTop: 24 }}>
        <button role="tab" id="t-p" aria-selected={tab === "products"} aria-controls="pn-p" onClick={() => setTab("products")}>{t("Produk saya")}</button>
        <button role="tab" id="t-o" aria-selected={tab === "orders"} aria-controls="pn-o" onClick={() => setTab("orders")}>{t("Pesanan masuk")}{fresh > 0 && <><span className="count" aria-hidden="true">{fresh > 9 ? "9+" : fresh}</span><span className="sr-only">, {t("{n} baru", { n: fresh })}</span></>}</button>
        <button role="tab" id="t-r" aria-selected={tab === "reviews"} aria-controls="pn-r" onClick={() => setTab("reviews")}>{t("Ulasan pembeli")}</button>
        <button role="tab" id="t-pay" aria-selected={tab === "payments"} aria-controls="pn-pay" onClick={() => setTab("payments")}>{t("Pembayaran")}</button>
      </div>
      {tab === "products" ? (
        <div role="tabpanel" id="pn-p" aria-labelledby="t-p">
          <Async s={products} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Belum ada produk")}><p>{t("Tambahkan produk pertama Anda.")}</p><Link className="btn" href="/seller/products/new">{t("Tambah produk")}</Link></EmptyState> : null)}>
            {(d) => (
              <div className="table-wrap"><table>
                <caption className="sr-only">{t("Produk saya")}</caption>
                <thead><tr><th scope="col">{t("Produk")}</th><th scope="col" className="num">{t("Harga")}</th><th scope="col" className="num">{t("Stok")}</th><th scope="col">{t("Rating")}</th><th scope="col">{t("Status")}</th><th scope="col">{t("Aksi")}</th></tr></thead>
                <tbody>{d.map((p) => (
                  <tr key={p.id}>
                    <td>{p.title}</td><td className="num">{idr(p.priceIdr)}</td><td className="num">{p.stock}</td>
                    <td><Stars value={stats.data?.products.find((x) => x.id === p.id)?.rating.avg ?? 0} count={stats.data?.products.find((x) => x.id === p.id)?.rating.count ?? 0} size={14} /></td>
                    <td><span className="badge status">{t(p.stock <= 0 && p.status === "ACTIVE" ? "Habis" : STATUS_LABEL[p.status])}</span></td>
                    <td className="row">
                      {p.status !== "TAKEN_DOWN" && <Link href={`/seller/products/${p.id}/edit`}>{t("Ubah")}<span className="sr-only"> {p.title}</span></Link>}
                      {p.status === "ACTIVE" && <button className="linklike" onClick={() => run(() => api(`/api/products/${p.id}/archive`, { method: "POST" }), "Produk diarsipkan", products.reload)}>{t("Arsipkan")}<span className="sr-only"> {p.title}</span></button>}
                      {p.status === "ARCHIVED" && <button className="linklike" onClick={() => run(() => api(`/api/products/${p.id}/unarchive`, { method: "POST" }), "Produk diaktifkan", products.reload)}>{t("Aktifkan")}<span className="sr-only"> {p.title}</span></button>}
                    </td>
                  </tr>))}</tbody>
              </table></div>
            )}
          </Async>
        </div>
      ) : tab === "payments" ? (
        <div role="tabpanel" id="pn-pay" aria-labelledby="t-pay"><PaymentChannelsTab /></div>
      ) : tab === "reviews" ? (
        <div role="tabpanel" id="pn-r" aria-labelledby="t-r">
          <Async s={reviews} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Belum ada ulasan")}><p>{t("Ulasan muncul setelah pembeli menerima barang.")}</p></EmptyState> : null)}>
            {(d) => <ul className="review-list">{d.map((r) => <ReviewItem key={r.id} r={r} onDone={reviews.reload} />)}</ul>}
          </Async>
        </div>
      ) : (
        <div role="tabpanel" id="pn-o" aria-labelledby="t-o">
          <Async s={orders} skeleton={<Skeleton />} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada pesanan masuk")} /> : null)}>
            {(d) => (
              <div className="table-wrap"><table>
                <caption className="sr-only">{t("Pesanan masuk")}</caption>
                <thead><tr><th scope="col">{t("Pesanan")}</th><th scope="col" className="num">{t("Total")}</th><th scope="col">{t("Status")}</th><th scope="col">{t("Pembayaran")}</th><th scope="col">{t("Aksi")}</th></tr></thead>
                <tbody>{d.items.map((o) => (
                  <tr key={o.id}>
                    <td>#{o.id.slice(0, 8)}</td><td className="num">{idr(o.totalIdr)}</td><td><span className="badge status">{t(STATUS_LABEL[o.status])}</span></td>
                    <td><PaymentBadge method={o.paymentMethod} status={o.paymentStatus} provider={o.paymentProvider} /></td>
                    <td className="act-cell">
                      <OrderActions o={o} run={run} reload={orders.reload} />
                    </td>
                  </tr>))}</tbody>
              </table></div>
            )}
          </Async>
          <p className="hint" style={{ marginTop: 12 }}>{t("Hanya data milik penjual ini yang tampil.")}</p>
        </div>
      )}
      </>)}
      {toast.node}
    </>
  );
}
