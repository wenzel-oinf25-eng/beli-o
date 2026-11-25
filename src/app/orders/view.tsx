"use client";
import Link from "next/link";
import { useState } from "react";
import { Async, EmptyState, Field, Skeleton, useToast } from "@/components/ui";
import { StarInput } from "@/components/stars";
import { api, ApiError, idr, STATUS_LABEL, useApi } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";

interface Order { id: string; status: string; totalIdr: number; handoverType: string; placedAt: string }
interface Detail extends Order { items: { id: string; item: string; titleSnapshot: string; unitPriceIdr: number; quantity: number }[] }

function Items({ id, canReview, toast }: { id: string; canReview: boolean; toast: (m: string, bad?: boolean) => void }) {
  const t = useT();
  const d = useApi<Detail>(`/api/orders/${id}`);
  const [form, setForm] = useState<string | null>(null);
  const [rating, setRating] = useState(5);
  const [comment, setComment] = useState("");
  const [reviewed, setReviewed] = useState<string[]>([]);
  async function submit(itemId: string, product: string) {
    try { await api("/api/reviews", { method: "POST", body: { orderItemId: itemId, productId: product, rating, comment } }); setReviewed((r) => [...r, itemId]); setForm(null); toast(t("Ulasan terkirim")); }
    catch (e) { if (e instanceof ApiError && e.status === 409) { setReviewed((r) => [...r, itemId]); setForm(null); toast(t("Barang ini sudah diulas")); } else toast(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  }
  return (
    <Async s={d} skeleton={<Skeleton rows={1} h={48} />}>
      {(o) => (
        <ul style={{ listStyle: "none", padding: 0, margin: "12px 0 0" }}>
          {o.items.map((i) => (
            <li key={i.id} style={{ padding: "8px 0", borderTop: "1px solid var(--line)" }}>
              <div className="row between"><span>{i.quantity} × {i.titleSnapshot}</span><span>{idr(i.unitPriceIdr * i.quantity)}</span></div>
              {canReview && !reviewed.includes(i.id) && form !== i.id && <button className="linklike" onClick={() => { setForm(i.id); setRating(5); setComment(""); }}>{t("Tulis ulasan")}<span className="sr-only"> {i.titleSnapshot}</span></button>}
              {reviewed.includes(i.id) && <span className="badge verified">{t("Sudah diulas")}</span>}
              {form === i.id && (
                <form onSubmit={(e) => { e.preventDefault(); submit(i.id, i.item); }} style={{ marginTop: 8 }}>
                  <StarInput value={rating} onChange={setRating} label={t("Penilaian (klik bintang)")} />
                  <Field id={`c-${i.id}`} label={t("Komentar")}><textarea id={`c-${i.id}`} value={comment} onChange={(e) => setComment(e.target.value)} /></Field>
                  <div className="row"><button className="btn small">{t("Kirim ulasan")}</button><button type="button" className="btn small secondary" onClick={() => setForm(null)}>{t("Batal")}</button></div>
                </form>
              )}
            </li>
          ))}
        </ul>
      )}
    </Async>
  );
}

export function OrdersView() {
  const t = useT();
  const lang = useLang();
  const [status, setStatus] = useState("");
  const orders = useApi<{ items: Order[] }>(`/api/orders?pageSize=50${status ? `&status=${status}` : ""}`);
  const [open, setOpen] = useState<string | null>(null);
  const toast = useToast();
  const act = async (id: string, action: "cancel" | "received") => {
    try { await api(`/api/orders/${id}/${action}`, { method: "POST" }); toast.show(t(action === "cancel" ? "Pesanan dibatalkan, stok dikembalikan" : "Pesanan ditandai diterima")); orders.reload(); }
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
          <article key={o.id} className="card" aria-label={t("Pesanan {id}", { id: o.id.slice(0, 8) })}>
            <div className="row between">
              <div><strong>#{o.id.slice(0, 8)}</strong> <span className="muted">{new Date(o.placedAt).toLocaleDateString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short", year: "numeric" })}</span></div>
              <span className="badge status">{t(STATUS_LABEL[o.status])}</span>
            </div>
            <p style={{ margin: "8px 0" }}>{t(o.handoverType === "MEETING_POINT" ? "Ambil di titik temu" : "Dikirim ke alamat")} · <strong>{idr(o.totalIdr)}</strong></p>
            <div className="row">
              <button className="btn small secondary" aria-expanded={open === o.id} onClick={() => setOpen(open === o.id ? null : o.id)}>{t(open === o.id ? "Sembunyikan barang" : "Lihat barang")}</button>
              {(o.status === "PENDING" || o.status === "ACCEPTED") && <button className="btn small danger" onClick={() => act(o.id, "cancel")}>{t("Batalkan")}</button>}
              {o.status === "READY" && <button className="btn small" onClick={() => act(o.id, "received")}>{t("Sudah saya terima")}</button>}
            </div>
            {open === o.id && <Items id={o.id} canReview={o.status === "RECEIVED"} toast={toast.show} />}
          </article>
        ))}
      </Async>
      {toast.node}
    </>
  );
}
