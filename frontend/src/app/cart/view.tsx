"use client";
import Link from "next/link";
import { useEffect, useState } from "react";
import { SafeImage } from "@/components/safe-image";
import { Async, EmptyState, Skeleton, useToast } from "@/components/ui";
import { api, ApiError, idr, useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Line { id: string; itemId: string; title: string; priceIdr: number; stock: number; quantity: number; available: boolean }
interface P { id: string; title: string; description?: string; imageUrl?: string; priceIdr: number; stock: number; status: string }

export function CartView() {
  const t = useT();
  const cart = useApi<Line[]>("/cart");
  const [products, setProducts] = useState<Record<string, P>>({});
  const toast = useToast();
  useEffect(() => {
    const items = cart.data ?? [];
    Promise.all(items.map((i) => api<P>(`/products/${i.itemId}`).catch(() => null))).then((ps) => setProducts(Object.fromEntries(ps.filter((p): p is P => !!p).map((p) => [p.id, p]))));
  }, [cart.data]);
  const run = async (fn: () => Promise<unknown>) => {
    try { await fn(); cart.reload(); } catch (e) { toast.show(e instanceof ApiError ? t(e.message) : t("Gagal"), true); }
  };
  return (
    <>
      <ol className="steps" aria-label={t("Langkah belanja")}><li aria-current="step">1 {t("Keranjang")}</li><li>2 {t("Checkout")}</li><li>3 {t("Selesai")}</li></ol>
      <h1>{t("Keranjang")}</h1>
      <Async s={cart} skeleton={<Skeleton />} empty={(d) => (d.length === 0 ? <EmptyState title={t("Keranjang kosong")}><p>{t("cart.emptyHint")}</p><Link className="btn" href="/catalog">{t("Lihat katalog")}</Link></EmptyState> : null)}>
        {(d) => {
          const total = d.reduce((s, l) => s + l.priceIdr * l.quantity, 0);
          const blocked = d.some((l) => !l.available || l.stock < l.quantity);
          return (
            <div className="two">
              <ul className="cart-list" aria-label={t("Isi keranjang")}>
                {d.map((l) => {
                  const p = products[l.itemId];
                  const bad = !l.available || l.stock < l.quantity;
                  const setQty = (q: number) => q >= 1 && q !== l.quantity && run(() => api(`/cart/items/${l.id}`, { method: "PATCH", body: { quantity: q } }));
                  return (
                    <li key={l.id} className="cart-item">
                      <div className="thumb-img">{p?.imageUrl ? <SafeImage src={p.imageUrl} alt={l.title} sizes="96px" /> : <span aria-hidden="true">{l.title.slice(0, 1).toUpperCase()}</span>}</div>
                      <div>
                        <h3><Link href={`/products/${l.itemId}`}>{l.title}</Link></h3>
                        {p && <p className="desc">{p.description || t("Penjual belum menulis deskripsi.")}</p>}
                        <span className="unit">{idr(l.priceIdr)}</span>
                        {bad && <div className="err">{!l.available ? t("Produk tidak tersedia") : t("Stok tersisa {n}", { n: l.stock })}</div>}
                      </div>
                      <div className="cart-side">
                        <div className="qty" role="group" aria-label={`${t("Jumlah")} ${l.title}`}>
                          <button type="button" aria-label={t("Kurangi jumlah")} disabled={l.quantity <= 1} onClick={() => setQty(l.quantity - 1)}>−</button>
                          <input id={`q-${l.id}`} key={l.quantity} type="number" min={1} defaultValue={l.quantity} aria-label={`${t("Jumlah")} ${l.title}`} onBlur={(e) => setQty(Number(e.target.value))} />
                          <button type="button" aria-label={t("Tambah jumlah")} onClick={() => setQty(l.quantity + 1)}>+</button>
                        </div>
                        <span className="sub">{idr(l.priceIdr * l.quantity)}</span>
                        <button className="linklike" onClick={() => run(() => api(`/cart/items/${l.id}`, { method: "DELETE" }))}>{t("Hapus")}<span className="sr-only"> {l.title}</span></button>
                      </div>
                    </li>
                  );
                })}
              </ul>
              <aside className="card" aria-label={t("Ringkasan")}>
                <h2>{t("Ringkasan")}</h2>
                <div className="totals"><div className="line"><span>{t("{n} barang", { n: d.length })}</span><span>{idr(total)}</span></div><p className="hint">{t("Biaya layanan dan ongkir dihitung di checkout.")}</p></div>
                <Link className="btn" aria-disabled={blocked} style={{ width: "100%", marginTop: 12 }} href={blocked ? "#" : "/checkout"} onClick={(e) => blocked && e.preventDefault()}>{t("cart.toCheckout")}</Link>
                <button className="btn secondary" style={{ width: "100%", marginTop: 8 }} onClick={() => run(() => api("/cart", { method: "DELETE" }))}>{t("cart.clear")}</button>
              </aside>
            </div>
          );
        }}
      </Async>
      {toast.node}
    </>
  );
}
