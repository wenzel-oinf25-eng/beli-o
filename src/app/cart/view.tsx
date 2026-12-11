"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { SafeImage } from "@/components/safe-image";
import { Async, EmptyState, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Line { id: string; item: string; quantity: number }
interface P { id: string; title: string; description?: string; imageUrl?: string; priceIdr: number; stock: number; status: string }

export function CartView() {
  const t = useT();
  const cart = useApi<{ items: Line[] }>("/api/cart");
  const [products, setProducts] = useState<Record<string, P>>({});
  const toast = useToast();
  useEffect(() => {
    const items = cart.data?.items ?? [];
    Promise.all(items.map((i) => api<P>(`/api/products/${i.item}`).catch(() => null))).then((ps) => setProducts(Object.fromEntries(ps.filter((p): p is P => !!p).map((p) => [p.id, p]))));
  }, [cart.data]);
  const run = async (fn: () => Promise<unknown>) => {
    try { await fn(); cart.reload(); } catch (e) { toast.show(e instanceof ApiError ? t(e.message) : t("Gagal"), true); }
  };
  return (
    <>
      <ol className="steps" aria-label={t("Langkah belanja")}><li aria-current="step">1 {t("Keranjang")}</li><li>2 {t("Checkout")}</li><li>3 {t("Selesai")}</li></ol>
      <h1>{t("Keranjang")}</h1>
      <Async s={cart} skeleton={<Skeleton />} empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Keranjang kosong")}><p>{t("cart.emptyHint")}</p><Link className="btn" href="/catalog">{t("Lihat katalog")}</Link></EmptyState> : null)}>
        {(d) => {
          const total = d.items.reduce((s, l) => s + (products[l.item]?.priceIdr ?? 0) * l.quantity, 0);
          const blocked = d.items.some((l) => products[l.item] && (products[l.item].status !== "ACTIVE" || products[l.item].stock < l.quantity));
          return (
            <div className="two">
              <ul className="cart-list" aria-label={t("Isi keranjang")}>
                {d.items.map((l) => {
                  const p = products[l.item];
                  const bad = p && (p.status !== "ACTIVE" || p.stock < l.quantity);
                  const setQty = (q: number) => q >= 1 && q !== l.quantity && run(() => api(`/api/cart/items/${l.id}`, { method: "PATCH", body: { quantity: q } }));
                  return (
                    <li key={l.id} className="cart-item">
                      <div className="thumb-img">{p?.imageUrl ? <SafeImage src={p.imageUrl} alt={p.title} sizes="96px" /> : <span aria-hidden="true">{p ? p.title.slice(0, 1).toUpperCase() : ""}</span>}</div>
                      <div>
                        {p ? <h3><Link href={`/products/${p.id}`}>{p.title}</Link></h3> : <span className="muted">{t("Memuat…")}</span>}
                        {p && <p className="desc">{p.description || t("Penjual belum menulis deskripsi.")}</p>}
                        {p && <span className="unit">{idr(p.priceIdr)}</span>}
                        {bad && <div className="err">{p.status !== "ACTIVE" ? t("Produk tidak tersedia") : t("Stok tersisa {n}", { n: p.stock })}</div>}
                      </div>
                      <div className="cart-side">
                        <div className="qty" role="group" aria-label={`${t("Jumlah")} ${p?.title ?? ""}`}>
                          <button type="button" aria-label={t("Kurangi jumlah")} disabled={l.quantity <= 1} onClick={() => setQty(l.quantity - 1)}>−</button>
                          <input id={`q-${l.id}`} key={l.quantity} type="number" min={1} defaultValue={l.quantity} aria-label={`${t("Jumlah")} ${p?.title ?? ""}`} onBlur={(e) => setQty(Number(e.target.value))} />
                          <button type="button" aria-label={t("Tambah jumlah")} onClick={() => setQty(l.quantity + 1)}>+</button>
                        </div>
                        {p && <span className="sub">{idr(p.priceIdr * l.quantity)}</span>}
                        <button className="linklike" onClick={() => run(() => api(`/api/cart/items/${l.id}`, { method: "DELETE" }))}>{t("Hapus")}<span className="sr-only"> {p?.title}</span></button>
                      </div>
                    </li>
                  );
                })}
              </ul>
              <aside className="card" aria-label={t("Ringkasan")}>
                <h2>{t("Ringkasan")}</h2>
                <div className="totals"><div className="line"><span>{t("{n} barang", { n: d.items.length })}</span><span>{idr(total)}</span></div><p className="hint">{t("Biaya layanan dan ongkir dihitung di checkout.")}</p></div>
                <Link className="btn" aria-disabled={blocked} style={{ width: "100%", marginTop: 12 }} href={blocked ? "#" : "/checkout"} onClick={(e) => blocked && e.preventDefault()}>{t("cart.toCheckout")}</Link>
                <button className="btn secondary" style={{ width: "100%", marginTop: 8 }} onClick={() => run(() => api("/api/cart", { method: "DELETE" }))}>{t("cart.clear")}</button>
              </aside>
            </div>
          );
        }}
      </Async>
      {toast.node}
    </>
  );
}
