"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Field, Skeleton } from "@/components/ui";
import { api, ApiError, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface P { title: string; description: string; priceIdr: number; stock: number; imageUrl?: string; categoryIds: string[] }

export function ProductForm({ id }: { id?: string }) {
  const t = useT();
  const router = useRouter();
  const cats = useApi<{ id: string; name: string }[]>("/api/categories");
  const existing = useApi<P>(id ? `/api/products/${id}` : null);
  const [f, setF] = useState({ title: "", description: "", priceIdr: "", stock: "", imageUrl: "", categoryIds: [] as string[] });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formErr, setFormErr] = useState<string>();
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    const p = existing.data;
    if (p) setF({ title: p.title, description: p.description, priceIdr: String(p.priceIdr), stock: String(p.stock), imageUrl: p.imageUrl ?? "", categoryIds: p.categoryIds });
  }, [existing.data]);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const er: Record<string, string> = {};
    if (!f.title.trim()) er.title = t("Judul wajib diisi.");
    if (!(Number(f.priceIdr) > 0)) er.priceIdr = t("Harga harus lebih dari 0.");
    if (!(Number.isInteger(Number(f.stock)) && Number(f.stock) >= 0) || f.stock === "") er.stock = t("Stok minimal 0.");
    setErrors(er); setFormErr(undefined);
    if (Object.keys(er).length) return;
    setBusy(true);
    try {
      await api(id ? `/api/products/${id}` : "/api/products", { method: id ? "PATCH" : "POST", body: { ...f, priceIdr: Number(f.priceIdr), stock: Number(f.stock) } });
      router.push("/seller"); router.refresh();
    } catch (err) { setFormErr(t(err instanceof ApiError ? err.message : "Gagal menyimpan")); setBusy(false); }
  }
  if (id && existing.loading) return <Skeleton rows={4} h={56} />;
  return (
    <div className="card narrow" style={{ maxWidth: 640 }}>
      <h1>{t(id ? "Ubah produk" : "Tambah produk")}</h1>
      {formErr && <div className="banner bad" role="alert">{formErr}</div>}
      <form onSubmit={submit} noValidate>
        <Field id="title" label={t("Judul")} error={errors.title}><input id="title" value={f.title} onChange={(e) => setF({ ...f, title: e.target.value })} aria-describedby={errors.title ? "title-err" : undefined} aria-invalid={!!errors.title} /></Field>
        <Field id="desc" label={t("Deskripsi")}><textarea id="desc" value={f.description} onChange={(e) => setF({ ...f, description: e.target.value })} /></Field>
        <div className="row" style={{ alignItems: "flex-start" }}>
          <div style={{ flex: 1, minWidth: 160 }}><Field id="price" label={t("Harga (Rp)")} error={errors.priceIdr}><input id="price" type="number" min={1} value={f.priceIdr} onChange={(e) => setF({ ...f, priceIdr: e.target.value })} aria-describedby={errors.priceIdr ? "price-err" : undefined} aria-invalid={!!errors.priceIdr} /></Field></div>
          <div style={{ flex: 1, minWidth: 160 }}><Field id="stock" label={t("Stok")} error={errors.stock}><input id="stock" type="number" min={0} value={f.stock} onChange={(e) => setF({ ...f, stock: e.target.value })} aria-describedby={errors.stock ? "stock-err" : undefined} aria-invalid={!!errors.stock} /></Field></div>
        </div>
        <Field id="img" label={t("Tautan gambar")} hint={t("Opsional.")}><input id="img" value={f.imageUrl} onChange={(e) => setF({ ...f, imageUrl: e.target.value })} aria-describedby="img-hint" /></Field>
        <fieldset>
          <legend className="legend">{t("Kategori")}</legend>
          {cats.data?.map((c) => (
            <div className="choice" key={c.id}><input id={`c-${c.id}`} type="checkbox" checked={f.categoryIds.includes(c.id)} onChange={(e) => setF({ ...f, categoryIds: e.target.checked ? [...f.categoryIds, c.id] : f.categoryIds.filter((x) => x !== c.id) })} /><label htmlFor={`c-${c.id}`}>{c.name}</label></div>
          ))}
        </fieldset>
        <div className="row"><button className="btn" disabled={busy}>{t(busy ? "Menyimpan…" : "Simpan")}</button><Link className="btn secondary" href="/seller">{t("Batal")}</Link></div>
      </form>
    </div>
  );
}
