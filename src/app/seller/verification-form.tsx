"use client";
import { useState } from "react";
import { Field, describe } from "@/components/ui";
import { SafeImage } from "@/components/safe-image";
import { Stars } from "@/components/stars";
import { api, ApiError } from "@/lib/client-api";
import { useT } from "@/lib/i18n";
import { encodeEvidence, type VerificationForm } from "@/lib/verification-form";

type Draft = Omit<VerificationForm, "rating">;
const EMPTY: Draft = { shopName: "", ownerName: "", nik: "", ktpUrl: "", shopPhotoUrl: "", whatsapp: "", category: "", shopDesc: "", reason: "" };

async function uploadImage(file: File): Promise<string> {
  const fd = new FormData(); fd.append("file", file);
  const res = await fetch("/api/uploads", { method: "POST", body: fd });
  const j = (await res.json().catch(() => ({}))) as { url?: string; error?: string };
  if (!res.ok || !j.url) throw new Error(j.error ?? "Gagal mengunggah gambar");
  return j.url;
}

function ImageField({ id, label, hint, value, error, onChange }: { id: string; label: string; hint: string; value: string; error?: string; onChange: (url: string) => void }) {
  const t = useT();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string>();
  async function pick(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    setErr(undefined); setBusy(true);
    try { onChange(await uploadImage(file)); }
    catch (x) { setErr(t(x instanceof Error ? x.message : "Gagal mengunggah gambar")); }
    finally { setBusy(false); e.target.value = ""; }
  }
  return (
    <div className="upload">
      <Field id={id} label={label} hint={hint} error={error ?? err}>
        <input id={id} type="file" accept="image/jpeg,image/png,image/webp" onChange={pick} disabled={busy} {...describe(id, error ?? err, hint)} />
      </Field>
      {busy && <p className="hint" role="status">{t("Mengunggah…")}</p>}
      {value && !busy && (
        <div className="row" style={{ marginBottom: 12 }}>
          <SafeImage src={value} alt={t("Pratinjau {name}", { name: label })} width={96} height={96} style={{ objectFit: "cover", borderRadius: 8 }} />
          <button type="button" className="btn small secondary" onClick={() => onChange("")}>{t("Hapus gambar")}</button>
        </div>
      )}
    </div>
  );
}

export function VerificationRequestForm({ rating, onDone, onCancel }: { rating: { avg: number; count: number }; onDone: () => void; onCancel: () => void }) {
  const t = useT();
  const [f, setF] = useState<Draft>(EMPTY);
  const [agree, setAgree] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formErr, setFormErr] = useState<string>();
  const [busy, setBusy] = useState(false);
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setF((cur) => ({ ...cur, [k]: v }));

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const er: Record<string, string> = {};
    if (!f.shopName.trim()) er.shopName = t("Nama toko wajib diisi.");
    if (!f.ownerName.trim()) er.ownerName = t("Nama pemilik wajib diisi.");
    if (!/^\d{16}$/.test(f.nik.trim())) er.nik = t("NIK harus 16 digit angka.");
    if (!f.ktpUrl) er.ktpUrl = t("Foto KTP wajib diunggah.");
    if (!/^(\+62|62|0)8\d{7,12}$/.test(f.whatsapp.replace(/[\s-]/g, ""))) er.whatsapp = t("Nomor WhatsApp tidak valid, contoh: 081234567890.");
    if (f.reason.trim().length < 20) er.reason = t("Alasan minimal 20 karakter.");
    if (!agree) er.agree = t("Anda perlu menyetujui pernyataan ini.");
    setErrors(er); setFormErr(undefined);
    if (Object.keys(er).length) return;
    setBusy(true);
    try {
      const clean = Object.fromEntries(Object.entries(f).map(([k, v]) => [k, v.trim()])) as Draft;
      await api("/api/verifications", { method: "POST", body: { evidenceUrl: encodeEvidence({ ...clean, rating }) } });
      onDone();
    } catch (x) { setFormErr(t(x instanceof ApiError ? x.message : "Gagal")); }
    finally { setBusy(false); }
  }

  return (
    <form onSubmit={submit} noValidate className="vform" aria-label={t("Formulir pengajuan verifikasi")}>
      <p className="hint">{t("Lengkapi data berikut. Admin memeriksanya sebelum toko Anda mendapat badge terverifikasi.")}</p>

      <fieldset>
        <legend className="legend">{t("Data toko")}</legend>
        <Field id="vf-shop" label={t("Nama toko")} error={errors.shopName}><input id="vf-shop" value={f.shopName} maxLength={80} onChange={(e) => set("shopName", e.target.value)} {...describe("vf-shop", errors.shopName)} /></Field>
        <div className="row" style={{ alignItems: "flex-start" }}>
          <div style={{ flex: 1, minWidth: 200 }}>
            <Field id="vf-cat" label={t("Jenis barang yang dijual")} hint={t("Opsional. Contoh: buku bekas, elektronik.")}><input id="vf-cat" value={f.category} maxLength={80} onChange={(e) => set("category", e.target.value)} aria-describedby="vf-cat-hint" /></Field>
          </div>
          <div style={{ flex: 1, minWidth: 200 }}>
            <Field id="vf-wa" label={t("Nomor WhatsApp")} error={errors.whatsapp}><input id="vf-wa" type="tel" inputMode="tel" value={f.whatsapp} onChange={(e) => set("whatsapp", e.target.value)} {...describe("vf-wa", errors.whatsapp)} /></Field>
          </div>
        </div>
        <Field id="vf-desc" label={t("Deskripsi toko")} hint={t("Opsional. Maksimal 300 karakter.")}><textarea id="vf-desc" rows={3} maxLength={300} value={f.shopDesc} onChange={(e) => set("shopDesc", e.target.value)} aria-describedby="vf-desc-hint" /></Field>
        <ImageField id="vf-shopimg" label={t("Foto toko atau produk")} hint={t("Opsional. JPG, PNG, atau WebP, maksimal 4 MB.")} value={f.shopPhotoUrl} onChange={(u) => set("shopPhotoUrl", u)} />
        <div className="shop-rating" aria-labelledby="vf-rate-h">
          <strong id="vf-rate-h">{t("Rating toko saat ini")}</strong>
          <Stars value={rating.avg} count={rating.count} size={16} />
          <span className="hint">{t("Diambil otomatis dari ulasan pembeli dan dikirim bersama pengajuan.")}</span>
        </div>
      </fieldset>

      <fieldset>
        <legend className="legend">{t("Identitas pemilik")}</legend>
        <div className="row" style={{ alignItems: "flex-start" }}>
          <div style={{ flex: 1, minWidth: 200 }}>
            <Field id="vf-owner" label={t("Nama sesuai KTP")} error={errors.ownerName}><input id="vf-owner" value={f.ownerName} maxLength={80} onChange={(e) => set("ownerName", e.target.value)} {...describe("vf-owner", errors.ownerName)} /></Field>
          </div>
          <div style={{ flex: 1, minWidth: 200 }}>
            <Field id="vf-nik" label={t("NIK")} error={errors.nik}><input id="vf-nik" inputMode="numeric" autoComplete="off" maxLength={16} value={f.nik} onChange={(e) => set("nik", e.target.value.replace(/\D/g, ""))} {...describe("vf-nik", errors.nik)} /></Field>
          </div>
        </div>
        <ImageField id="vf-ktp" label={t("Foto KTP")} hint={t("JPG, PNG, atau WebP, maksimal 4 MB. Pastikan tulisan terbaca jelas.")} value={f.ktpUrl} error={errors.ktpUrl} onChange={(u) => set("ktpUrl", u)} />
      </fieldset>

      <fieldset>
        <legend className="legend">{t("Alasan pengajuan")}</legend>
        <Field id="vf-reason" label={t("Mengapa toko Anda perlu diverifikasi?")} hint={t("Minimal 20 karakter.")} error={errors.reason}><textarea id="vf-reason" rows={4} maxLength={500} value={f.reason} onChange={(e) => set("reason", e.target.value)} {...describe("vf-reason", errors.reason, t("Minimal 20 karakter."))} /></Field>
        <div className="choice">
          <input id="vf-agree" type="checkbox" checked={agree} onChange={(e) => setAgree(e.target.checked)} {...describe("vf-agree", errors.agree)} />
          <label htmlFor="vf-agree">{t("Saya menyatakan data di atas benar dan bersedia diperiksa admin.")}</label>
        </div>
        {errors.agree && <span className="err" id="vf-agree-err">{errors.agree}</span>}
      </fieldset>

      {formErr && <p className="err" role="alert">{formErr}</p>}
      <div className="row"><button className="btn" disabled={busy}>{t(busy ? "Mengirim…" : "Kirim pengajuan")}</button><button type="button" className="btn secondary" onClick={onCancel}>{t("Batal")}</button></div>
    </form>
  );
}
