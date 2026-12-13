"use client";
import { useEffect, useMemo, useState } from "react";
import { Field, describe } from "@/components/ui";
import { api, ApiError } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Draft { shopName: string; ownerName: string; nik: string; whatsapp: string; category: string; shopDesc: string; reason: string }
const EMPTY: Draft = { shopName: "", ownerName: "", nik: "", whatsapp: "", category: "", shopDesc: "", reason: "" };
const MAX_BYTES = 4 << 20;

/** Berkas dipilih di peramban dan baru dikirim saat formulir dikirim (multipart); tidak ada unggahan ke layanan publik. */
function ImageField({ id, label, hint, file, error, onChange }: { id: string; label: string; hint: string; file: File | null; error?: string; onChange: (f: File | null) => void }) {
  const t = useT();
  const [err, setErr] = useState<string>();
  const preview = useMemo(() => (file ? URL.createObjectURL(file) : ""), [file]);
  useEffect(() => () => { if (preview) URL.revokeObjectURL(preview); }, [preview]);
  function pick(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0];
    e.target.value = "";
    if (!f) return;
    if (!/^image\/(jpeg|png|webp)$/.test(f.type)) return setErr(t("Berkas harus berupa gambar JPG, PNG, atau WebP."));
    if (f.size > MAX_BYTES) return setErr(t("Ukuran gambar maksimal 4 MB."));
    setErr(undefined); onChange(f);
  }
  return (
    <div className="upload">
      <Field id={id} label={label} hint={hint} error={error ?? err}>
        <input id={id} type="file" accept="image/jpeg,image/png,image/webp" onChange={pick} {...describe(id, error ?? err, hint)} />
      </Field>
      {file && (
        <div className="row" style={{ marginBottom: 12 }}>
          {/* eslint-disable-next-line @next/next/no-img-element -- pratinjau blob lokal */}
          <img src={preview} alt={t("Pratinjau {name}", { name: label })} width={96} height={96} style={{ objectFit: "cover", borderRadius: 8 }} />
          <button type="button" className="btn small secondary" onClick={() => onChange(null)}>{t("Hapus gambar")}</button>
        </div>
      )}
    </div>
  );
}

export function VerificationRequestForm({ onDone, onCancel }: { onDone: () => void; onCancel: () => void }) {
  const t = useT();
  const [f, setF] = useState<Draft>(EMPTY);
  const [ktp, setKtp] = useState<File | null>(null);
  const [shopImg, setShopImg] = useState<File | null>(null);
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
    if (!ktp) er.ktpUrl = t("Foto KTP wajib diunggah.");
    if (!/^(\+62|62|0)8\d{7,12}$/.test(f.whatsapp.replace(/[\s-]/g, ""))) er.whatsapp = t("Nomor WhatsApp tidak valid, contoh: 081234567890.");
    if (f.reason.trim().length < 20) er.reason = t("Alasan minimal 20 karakter.");
    if (!agree) er.agree = t("Anda perlu menyetujui pernyataan ini.");
    setErrors(er); setFormErr(undefined);
    if (Object.keys(er).length) return;
    setBusy(true);
    try {
      // NIK dan foto KTP dikirim multipart ke API Go dan disimpan di PostgreSQL (privat, hanya admin dan pemilik).
      const fd = new FormData();
      fd.append("storeName", f.shopName.trim()); fd.append("ownerName", f.ownerName.trim()); fd.append("idType", "KTP"); fd.append("nik", f.nik.trim());
      fd.append("phone", f.whatsapp.trim()); fd.append("category", f.category.trim()); fd.append("shopDesc", f.shopDesc.trim()); fd.append("reason", f.reason.trim());
      fd.append("idPhoto", ktp!);
      if (shopImg) fd.append("storePhoto", shopImg);
      await api("/seller/verification", { method: "POST", body: fd });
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
        <ImageField id="vf-shopimg" label={t("Foto toko atau produk")} hint={t("Opsional. JPG, PNG, atau WebP, maksimal 4 MB.")} file={shopImg} onChange={setShopImg} />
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
        <ImageField id="vf-ktp" label={t("Foto KTP")} hint={t("JPG, PNG, atau WebP, maksimal 4 MB. Pastikan tulisan terbaca jelas.")} file={ktp} error={errors.ktpUrl} onChange={setKtp} />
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
