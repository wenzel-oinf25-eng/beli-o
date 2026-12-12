"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { Async, Confirm, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { PayPanel } from "@/components/pay-panel";
import { StarInput } from "@/components/stars";
import { SafeImage } from "@/components/safe-image";
import { api, ApiError, idr, STATUS_LABEL, useApi } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";
import { METHOD_LABEL } from "@/lib/payment-catalog";
import { markAllNotifsRead, orderBadge, useNotifs } from "@/lib/notif-store";

interface Order { id: string; seller?: string; status: string; totalIdr: number; handoverType: string; placedAt: string; paymentMethod: "COD" | "TRANSFER_SIM" | "QRIS_SIM" | "PAYLATER_SIM"; paymentProvider?: string; paymentStatus: "UNPAID" | "REPORTED" | "CONFIRMED" }
interface Detail extends Order { items: { id: string; item: string; titleSnapshot: string; unitPriceIdr: number; quantity: number }[] }

function ReviewProduct({ id, fallback }: { id: string; fallback: string }) {
  const p = useApi<{ title: string; description?: string; imageUrl?: string }>(`/api/products/${id}`);
  const title = p.data?.title ?? fallback;
  return (
    <div className="rform-product">
      <div className="thumb-img">{p.data?.imageUrl ? <SafeImage src={p.data.imageUrl} alt="" sizes="64px" /> : <span aria-hidden="true">{title.slice(0, 1).toUpperCase()}</span>}</div>
      <div><strong>{title}</strong>{p.data?.description && <p className="desc">{p.data.description}</p>}</div>
    </div>
  );
}

function OrderLine({ i }: { i: Detail["items"][number] }) {
  const t = useT();
  const p = useApi<{ imageUrl?: string; description?: string }>(`/api/products/${i.item}`);
  return (
    <li className="order-line">
      <Link href={`/products/${i.item}`} className="thumb-img" aria-label={i.titleSnapshot}>{p.data?.imageUrl ? <SafeImage src={p.data.imageUrl} alt="" sizes="80px" /> : <span aria-hidden="true">{i.titleSnapshot.slice(0, 1).toUpperCase()}</span>}</Link>
      <div className="ol-main">
        <Link href={`/products/${i.item}`}><strong>{i.titleSnapshot}</strong></Link>
        {p.data?.description && <p className="desc">{p.data.description}</p>}
        <p className="muted" style={{ margin: 0 }}>{t("{n} unit", { n: i.quantity })} × {idr(i.unitPriceIdr)}</p>
      </div>
      <div className="ol-price"><strong>{idr(i.unitPriceIdr * i.quantity)}</strong></div>
    </li>
  );
}

/** Barang pesanan seperti di keranjang: gambar, jumlah unit, harga. */
function ItemsList({ id }: { id: string }) {
  const d = useApi<Detail>(`/api/orders/${id}`);
  return (
    <Async s={d} skeleton={<Skeleton rows={1} h={80} />}>
      {(o) => <ul className="order-lines">{o.items.map((i) => <OrderLine key={i.id} i={i} />)}</ul>}
    </Async>
  );
}

/** Ulasan satu per satu: barang pertama, lalu berikutnya. Setiap barang bisa dikirim atau dilewati. */
function ReviewWizard({ id, toast }: { id: string; toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const d = useApi<Detail>(`/api/orders/${id}`);
  const [pos, setPos] = useState(0);
  const [done, setDone] = useState<{ sent: number; skipped: number }>({ sent: 0, skipped: 0 });
  const [rating, setRating] = useState(5);
  const [comment, setComment] = useState("");
  const [busy, setBusy] = useState(false);
  const next = (k: "sent" | "skipped") => { setDone((x) => ({ ...x, [k]: x[k] + 1 })); setPos((x) => x + 1); setRating(5); setComment(""); };
  return (
    <Async s={d} skeleton={<Skeleton rows={1} h={120} />}>
      {(o) => {
        const total = o.items.length;
        if (pos >= total) return <div className="flow-done" role="status"><strong>{t("Terima kasih!")}</strong> {t("{n} ulasan terkirim, {m} dilewati.", { n: done.sent, m: done.skipped })}</div>;
        const i = o.items[pos];
        const submit = async (e: React.FormEvent) => {
          e.preventDefault(); setBusy(true);
          try { await api("/api/reviews", { method: "POST", body: { orderItemId: i.id, productId: i.item, rating, comment } }); toast(t("Ulasan terkirim")); next("sent"); }
          catch (er) { if (er instanceof ApiError && er.status === 409) { toast(t("Barang ini sudah diulas")); next("skipped"); } else toast(t(er instanceof ApiError ? er.message : "Gagal"), true); }
          finally { setBusy(false); }
        };
        return (
          <form className="rform" onSubmit={submit}>
            <p className="hint" style={{ margin: 0 }}>{t("Barang {n} dari {total}", { n: pos + 1, total })}</p>
            <h3 style={{ fontSize: 18 }}>{t("Tulis ulasan")}</h3>
            <ReviewProduct id={i.item} fallback={i.titleSnapshot} />
            <StarInput value={rating} onChange={setRating} label={t("Penilaian (klik bintang)")} />
            <Field id={`c-${i.id}`} label={t("Komentar")} hint={t("Ceritakan kualitas barang dan pengalaman serah terimanya.")}><textarea id={`c-${i.id}`} rows={4} maxLength={500} placeholder={t("Tulis ulasan Anda…")} value={comment} onChange={(e) => setComment(e.target.value)} aria-describedby={`c-${i.id}-hint`} /></Field>
            <div className="row"><button className="btn small" disabled={busy}>{t(pos + 1 < total ? "Kirim dan lanjut" : "Kirim ulasan")}</button><button type="button" className="btn small secondary" onClick={() => next("skipped")}>{t("Lewati")}</button></div>
          </form>
        );
      }}
    </Async>
  );
}

/** Alur pesanan: langkah demi langkah. Hanya satu tindakan berikutnya yang ditampilkan. */
function OrderFlow({ o, act, toast }: { o: Order; act: (id: string, a: "cancel" | "received" | "payment/report") => void; toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const [confirmRecv, setConfirmRecv] = useState(false);
  const [review, setReview] = useState(false);
  if (o.status === "CANCELLED") return <p className="flow-note" role="status">{t("Pesanan ini dibatalkan.")}</p>;
  const needsPay = o.paymentMethod !== "COD";
  const steps: { key: string; label: string; done: boolean }[] = [
    { key: "placed", label: "Dipesan", done: true },
    ...(needsPay ? [{ key: "paid", label: "Dibayar", done: o.paymentStatus === "CONFIRMED" }] : []),
    { key: "accepted", label: "Diterima penjual", done: ["ACCEPTED", "READY", "RECEIVED"].includes(o.status) },
    { key: "ready", label: "Siap diambil", done: ["READY", "RECEIVED"].includes(o.status) },
    { key: "received", label: "Diterima", done: o.status === "RECEIVED" },
    { key: "review", label: "Ulasan", done: false },
  ];
  const cur = steps.find((x) => !x.done)?.key ?? "review";
  const cancellable = o.status === "PENDING" || o.status === "ACCEPTED";
  return (
    <div className="flow">
      <div className="flow-next">
        {cur === "paid" && (o.paymentStatus === "REPORTED"
          ? <p className="flow-note">{t("Pembayaran sudah Anda laporkan. Menunggu konfirmasi penjual.")}</p>
          : <div className="pay-box"><p className="flow-title">{t("Langkah berikutnya: bayar pesanan")}</p><PayPanel orderId={o.id} totalIdr={o.totalIdr} method={o.paymentMethod as "TRANSFER_SIM" | "QRIS_SIM" | "PAYLATER_SIM"} provider={o.paymentProvider ?? ""} seller={o.seller ?? ""} /><button className="btn small" onClick={() => act(o.id, "payment/report")}>{t("Saya sudah bayar")}</button></div>)}
        {cur === "accepted" && <p className="flow-note">{t("Menunggu penjual menerima pesanan Anda.")}</p>}
        {cur === "ready" && <p className="flow-note">{t("Penjual sedang menyiapkan barang. Anda akan diberi tahu saat siap diambil.")}</p>}
        {cur === "received" && (
          <div><p className="flow-title">{t("Langkah berikutnya: konfirmasi penerimaan")}</p><p className="flow-note">{t("Barang sudah siap. Tekan tombol setelah barang benar-benar ada di tangan Anda.")}</p>
            <button className="btn small" onClick={() => setConfirmRecv(true)}>{t("Sudah saya terima")}</button></div>)}
        {cur === "review" && (review ? <ReviewWizard id={o.id} toast={toast} /> : (
          <div><p className="flow-title">{t("Langkah terakhir: beri ulasan")}</p><p className="flow-note">{t("Ulasan Anda membantu pembeli lain. Ulasan ditulis per barang, satu per satu.")}</p>
            <button className="btn small" onClick={() => setReview(true)}>{t("Mulai beri ulasan")}</button></div>))}
        {cancellable && <div style={{ marginTop: 8 }}><button className="btn small danger" onClick={() => act(o.id, "cancel")}>{t("Batalkan")}</button></div>}
      </div>
      <Confirm open={confirmRecv} title={t("Konfirmasi penerimaan")} confirmLabel={t("Ya, sudah saya terima")} onCancel={() => setConfirmRecv(false)} onConfirm={() => { setConfirmRecv(false); act(o.id, "received"); }}>
        <p>{t("Pastikan barang sudah Anda terima dan sesuai. Setelah ini pesanan dianggap selesai.")}</p>
      </Confirm>
    </div>
  );
}

export function PaymentBadge({ method, status, provider }: { method: Order["paymentMethod"]; status: Order["paymentStatus"]; provider?: string }) {
  const t = useT();
  const how = method === "COD" ? t("Tunai (bayar di tempat)") : `${t(METHOD_LABEL[method])}${provider ? ` ${provider}` : ""} (${t("simulasi")})`;
  const cls = status === "CONFIRMED" ? "badge verified" : status === "REPORTED" ? "badge status" : "badge community";
  const label = status === "CONFIRMED" ? "Pembayaran terkonfirmasi" : status === "REPORTED" ? "Menunggu konfirmasi penjual" : method === "COD" ? "Dibayar saat serah terima" : "Belum dibayar";
  return <><span className="muted">{how}</span> · <span className={cls}>{t(label)}</span></>;
}

export function OrdersView() {
  const unseen = orderBadge("BUYER", useNotifs().items);
  useEffect(() => { if (unseen > 0) void markAllNotifsRead(); }, [unseen]);
  const t = useT();
  const lang = useLang();
  const [status, setStatus] = useState("");
  const orders = useApi<{ items: Order[] }>(`/api/orders?pageSize=50${status ? `&status=${status}` : ""}`);
  const toast = useToast();
  const act = async (id: string, action: "cancel" | "received" | "payment/report") => {
    try { await api(`/api/orders/${id}/${action}`, { method: "POST" }); toast.show(t(action === "cancel" ? "Pesanan dibatalkan, stok dikembalikan" : action === "received" ? "Pesanan ditandai diterima" : "Pembayaran dilaporkan, menunggu konfirmasi penjual")); orders.reload(); }
    catch (e) { toast.show(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  };
  return (
    <>
      <div className="row between"><h1>{t("Pesanan saya")}</h1>
        <div className="field" style={{ margin: 0 }}><label htmlFor="st">{t("Status")}</label>
          <select id="st" value={status} onChange={(e) => setStatus(e.target.value)}><option value="">{t("Semua")}</option>{["PENDING", "ACCEPTED", "READY", "RECEIVED", "CANCELLED"].map((s) => <option key={s} value={s}>{t(STATUS_LABEL[s])}</option>)}</select></div>
      </div>
      <Async s={orders} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada pesanan")}><p>{t("Pesanan Anda akan muncul di sini.")}</p><Link className="btn" href="/catalog">{t("Mulai belanja")}</Link></EmptyState> : null)}>
        {(d) => d.items.map((o) => (
          <article key={o.id} className="card order-card" aria-label={t("Pesanan {id}", { id: o.id.slice(0, 8) })}>
            <div className="row between">
              <div><strong>#{o.id.slice(0, 8)}</strong> <span className="muted">{new Date(o.placedAt).toLocaleDateString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short", year: "numeric" })}</span></div>
              <span className="badge status">{t(STATUS_LABEL[o.status])}</span>
            </div>
            <ItemsList id={o.id} />
            <div className="order-meta">
              <p><span className="muted">{t("Metode pembayaran")}</span><span><PaymentBadge method={o.paymentMethod} status={o.paymentStatus} provider={o.paymentProvider} /></span></p>
              <p><span className="muted">{t("Serah terima")}</span><span>{t(o.handoverType === "MEETING_POINT" ? "Ambil di titik temu" : "Dikirim ke alamat")}</span></p>
              <p className="order-total"><span>{t("Total")}</span><strong>{idr(o.totalIdr)}</strong></p>
            </div>
            <OrderFlow o={o} act={act} toast={toast.show} />
            <div className="row" style={{ marginTop: 8 }}><Link className="btn small secondary" href={`/chat?to=${o.seller}`}>{t("Chat penjual")}</Link></div>
          </article>
        ))}
      </Async>
      {toast.node}
    </>
  );
}
