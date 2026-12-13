"use client";
import { useState } from "react";
import { Async, Confirm, EmptyState, Field, Skeleton } from "@/components/ui";
import { Stars } from "@/components/stars";
import { api, ApiError, STATUS_LABEL } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export interface V {
  id: string; sellerId: string; status: string; evidenceUrl: string; submittedAt: string; rejectionReason?: string;
  storeName?: string; ownerName?: string; phone?: string; idType?: string; nik?: string; category?: string; shopDesc?: string; reason?: string;
  idPhotoUrl?: string; storePhotoUrl?: string; sellerName?: string; sellerEmail?: string; productCount?: number; storeRating?: { avg: number; count: number };
}
type Api<T> = { data?: T; error?: ApiError; loading: boolean; reload: () => void };

function Photo({ url, label }: { url: string; label: string }) {
  const t = useT();
  if (!url) return null;
  return (
    <figure className="thumb">
      <a href={url} target="_blank" rel="noreferrer noopener" aria-label={`${t("Buka {name} ukuran penuh", { name: label })} ${t("(tab baru)")}`}>
        {/* Foto privat dari PostgreSQL: hanya admin yang boleh memuatnya, jadi tidak lewat pengoptimal gambar Next. */}
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src={url} alt={label} width={160} height={110} loading="lazy" style={{ objectFit: "cover", borderRadius: 8 }} />
      </a>
      <figcaption className="hint">{label}</figcaption>
    </figure>
  );
}

function Detail({ k, v }: { k: string; v?: string }) {
  if (!v) return null;
  return <div><dt className="hint">{k}</dt><dd style={{ margin: 0, overflowWrap: "anywhere" }}>{v}</dd></div>;
}

function Request({ v, onApprove, onReject }: { v: V; onApprove: () => void; onReject: () => void }) {
  const t = useT();
  const who = v.storeName || v.sellerName || t("Penjual #{id}", { id: v.sellerId.slice(0, 8) });
  const legacy = !v.ownerName && !v.idPhotoUrl;
  return (
    <li className="card vcard">
      <div className="row between">
        <div>
          <h3 style={{ margin: 0 }}>{who}</h3>
          <span className="hint">{v.sellerEmail ?? t("Penjual {id}", { id: `#${v.sellerId.slice(0, 8)}` })} · {new Date(v.submittedAt).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })}</span>
        </div>
        <span className="badge status">{t(STATUS_LABEL[v.status])}</span>
      </div>
      {!legacy ? (
        <>
          <dl className="detail-grid">
            <Detail k={t("Nama pemilik (KTP)")} v={v.ownerName} />
            <Detail k={t("NIK")} v={v.nik} />
            <Detail k={t("Nomor WhatsApp")} v={v.phone} />
            <Detail k={t("Jenis barang yang dijual")} v={v.category} />
            <div><dt className="hint">{t("Rating toko")}</dt><dd style={{ margin: 0 }}><Stars value={v.storeRating?.avg ?? 0} count={v.storeRating?.count ?? 0} size={14} /></dd></div>
          </dl>
          {v.shopDesc && <p style={{ margin: "8px 0" }}><span className="hint">{t("Deskripsi toko")}</span><br />{v.shopDesc}</p>}
          <p style={{ margin: "8px 0" }}><span className="hint">{t("Alasan pengajuan")}</span><br />{v.reason}</p>
          <div className="thumbs"><Photo url={v.idPhotoUrl ?? ""} label={t(v.idType === "KTM" ? "Foto KTM" : "Foto KTP")} /><Photo url={v.storePhotoUrl ?? ""} label={t("Foto toko atau produk")} /></div>
        </>
      ) : (
        <p style={{ margin: "8px 0" }}>
          <span className="hint">{t("Bukti")}</span><br />
          {/^https?:\/\//i.test(v.evidenceUrl) ? <a href={v.evidenceUrl} target="_blank" rel="noreferrer noopener">{t("Lihat bukti")}<span className="sr-only"> {t("(tab baru)")}</span></a> : v.evidenceUrl}
        </p>
      )}
      {v.rejectionReason && <div className="reply"><strong>{t("Alasan penolakan")}</strong><p style={{ margin: 0 }}>{v.rejectionReason}</p></div>}
      {v.status === "PENDING" && (
        <div className="row">
          <button className="btn small" onClick={onApprove}>{t("Setujui")}<span className="sr-only"> {t("penjual {id}", { id: who })}</span></button>
          <button className="btn small danger" onClick={onReject}>{t("Tolak")}<span className="sr-only"> {t("penjual {id}", { id: who })}</span></button>
        </div>
      )}
    </li>
  );
}

export function VerificationsTab({ list, filter, setFilter, toast, onChanged }: { list: Api<V[]>; filter: string; setFilter: (s: string) => void; toast: (m: string, bad?: boolean) => void; onChanged: () => void }) {
  const t = useT();
  const [reject, setReject] = useState<V | null>(null);
  const [reason, setReason] = useState("");
  const [reasonErr, setReasonErr] = useState<string>();
  const run = async (fn: () => Promise<unknown>, ok: string, then: () => void) => {
    try { await fn(); toast(t(ok)); then(); onChanged(); } catch (e) { toast(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  };
  return (
    <section aria-labelledby="h-v">
      <div className="row between"><h2 id="h-v">{t("Pengajuan verifikasi penjual")}</h2>
        <div className="field" style={{ margin: 0 }}><label htmlFor="vf">{t("Status")}</label><select id="vf" value={filter} onChange={(e) => setFilter(e.target.value)}>{["PENDING", "APPROVED", "REJECTED"].map((s) => <option key={s} value={s}>{t(STATUS_LABEL[s])}</option>)}</select></div></div>
      <Async s={list} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Tidak ada pengajuan")} /> : null)}>
        {(d) => (
          <ul className="review-list">
            {d.map((v) => <Request key={v.id} v={v}
              onApprove={() => run(() => api(`/admin/verifications/${v.id}/approve`, { method: "POST" }), "Penjual diverifikasi", list.reload)}
              onReject={() => { setReject(v); setReason(""); setReasonErr(undefined); }} />)}
          </ul>
        )}
      </Async>
      <Confirm open={!!reject} title={t("Tolak pengajuan")} confirmLabel={t("Tolak")} danger onCancel={() => setReject(null)}
        onConfirm={() => { if (!reason.trim()) return setReasonErr(t("Alasan wajib diisi.")); const id = reject!.id; run(() => api(`/admin/verifications/${id}/reject`, { method: "POST", body: { reason } }), "Pengajuan ditolak", () => { setReject(null); list.reload(); }); }}>
        <Field id="rr" label={t("Alasan penolakan")} error={reasonErr}><textarea id="rr" value={reason} onChange={(e) => setReason(e.target.value)} aria-describedby={reasonErr ? "rr-err" : undefined} /></Field>
      </Confirm>
    </section>
  );
}
