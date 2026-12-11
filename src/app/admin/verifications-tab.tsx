"use client";
import { useState } from "react";
import { Async, Confirm, EmptyState, Field, Skeleton } from "@/components/ui";
import { SafeImage } from "@/components/safe-image";
import { Stars } from "@/components/stars";
import { api, ApiError, STATUS_LABEL } from "@/lib/client-api";
import { useT } from "@/lib/i18n";
import { isHttpUrl, parseEvidence } from "@/lib/verification-form";

export interface V { id: string; seller: string; status: string; evidenceUrl: string; submittedAt: string; rejectionReason?: string }
type Api<T> = { data?: T; error?: ApiError; loading: boolean; reload: () => void };

function Photo({ url, label }: { url: string; label: string }) {
  const t = useT();
  if (!isHttpUrl(url)) return null;
  return (
    <figure className="thumb">
      <a href={url} target="_blank" rel="noreferrer noopener" aria-label={`${t("Buka {name} ukuran penuh", { name: label })} ${t("(tab baru)")}`}>
        <SafeImage src={url} alt={label} width={160} height={110} style={{ objectFit: "cover", borderRadius: 8 }} />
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
  const ev = parseEvidence(v.evidenceUrl);
  const f = ev.kind === "form" ? ev.form : null;
  const who = f?.shopName || t("Penjual #{id}", { id: v.seller.slice(0, 8) });
  return (
    <li className="card vcard">
      <div className="row between">
        <div>
          <h3 style={{ margin: 0 }}>{who}</h3>
          <span className="hint">{t("Penjual {id}", { id: `#${v.seller.slice(0, 8)}` })} · {new Date(v.submittedAt).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" })}</span>
        </div>
        <span className="badge status">{t(STATUS_LABEL[v.status])}</span>
      </div>
      {f ? (
        <>
          <dl className="detail-grid">
            <Detail k={t("Nama pemilik (KTP)")} v={f.ownerName} />
            <Detail k={t("NIK")} v={f.nik} />
            <Detail k={t("Nomor WhatsApp")} v={f.whatsapp} />
            <Detail k={t("Jenis barang yang dijual")} v={f.category} />
            <div><dt className="hint">{t("Rating toko saat mengajukan")}</dt><dd style={{ margin: 0 }}><Stars value={f.rating.avg} count={f.rating.count} size={14} /></dd></div>
          </dl>
          {f.shopDesc && <p style={{ margin: "8px 0" }}><span className="hint">{t("Deskripsi toko")}</span><br />{f.shopDesc}</p>}
          <p style={{ margin: "8px 0" }}><span className="hint">{t("Alasan pengajuan")}</span><br />{f.reason}</p>
          <div className="thumbs"><Photo url={f.ktpUrl} label={t("Foto KTP")} /><Photo url={f.shopPhotoUrl} label={t("Foto toko atau produk")} /></div>
        </>
      ) : (
        <p style={{ margin: "8px 0" }}>
          <span className="hint">{t("Bukti")}</span><br />
          {ev.kind === "link" && isHttpUrl(ev.url) ? <a href={ev.url} target="_blank" rel="noreferrer noopener">{t("Lihat bukti")}<span className="sr-only"> {t("(tab baru)")}</span></a> : ev.kind === "link" ? ev.url : null}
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
              onApprove={() => run(() => api(`/api/admin/verifications/${v.id}/approve`, { method: "POST" }), "Penjual diverifikasi", list.reload)}
              onReject={() => { setReject(v); setReason(""); setReasonErr(undefined); }} />)}
          </ul>
        )}
      </Async>
      <Confirm open={!!reject} title={t("Tolak pengajuan")} confirmLabel={t("Tolak")} danger onCancel={() => setReject(null)}
        onConfirm={() => { if (!reason.trim()) return setReasonErr(t("Alasan wajib diisi.")); const id = reject!.id; run(() => api(`/api/admin/verifications/${id}/reject`, { method: "POST", body: { reason } }), "Pengajuan ditolak", () => { setReject(null); list.reload(); }); }}>
        <Field id="rr" label={t("Alasan penolakan")} error={reasonErr}><textarea id="rr" value={reason} onChange={(e) => setReason(e.target.value)} aria-describedby={reasonErr ? "rr-err" : undefined} /></Field>
      </Confirm>
    </section>
  );
}
