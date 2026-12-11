"use client";
import { useEffect, useMemo, useState } from "react";
import { CampusTag, Confirm, EmptyState, Field, Skeleton } from "@/components/ui";
import { SafeImage } from "@/components/safe-image";
import { Stars } from "@/components/stars";
import { RatingSummary, ReviewCard } from "@/components/reviews";
import { api, ApiError, idr } from "@/lib/client-api";
import { useT } from "@/lib/i18n";
import { InfoDialog } from "./modal";

export interface AdminProduct { id: string; title: string; priceIdr: number; stock: number; imageUrl?: string; seller: string; verified?: boolean; promoted?: boolean; rating?: { avg: number; count: number }; campus?: { name: string; location: string } | null }
interface Review { id: string; rating: number; comment: string; reply?: string; createdAt: string }
type Rating = { avg: number; count: number };

/** Muat semua produk aktif (halaman 50 per permintaan, maksimal 10 halaman). */
function useAllProducts(tick: number) {
  const [s, set] = useState<{ items?: AdminProduct[]; error?: string; loading: boolean }>({ loading: true });
  useEffect(() => {
    let live = true;
    (async () => {
      try {
        const all: AdminProduct[] = [];
        for (let page = 1; page <= 10; page++) {
          const r = await api<{ items: AdminProduct[] }>(`/api/products?page=${page}&pageSize=50`);
          all.push(...r.items);
          if (r.items.length < 50) break;
        }
        if (live) set({ items: all, loading: false });
      } catch (e) { if (live) set({ loading: false, error: e instanceof ApiError ? e.message : "Gagal" }); }
    })();
    return () => { live = false; };
  }, [tick]);
  return s;
}

/** Rating toko = rata-rata berbobot dari rating semua produknya. */
function shopRating(ps: AdminProduct[]): Rating {
  let n = 0, sum = 0;
  for (const p of ps) if (p.rating?.count) { n += p.rating.count; sum += p.rating.avg * p.rating.count; }
  return { avg: n ? sum / n : 0, count: n };
}

export function ProductsTab({ shopNames, toast, onChanged }: { shopNames: Record<string, string>; toast: (m: string, bad?: boolean) => void; onChanged?: () => void }) {
  const t = useT();
  const [tick, setTick] = useState(0);
  const all = useAllProducts(tick);
  const [q, setQ] = useState("");
  const [shop, setShop] = useState("");
  const [takedown, setTakedown] = useState<AdminProduct | null>(null);
  const [tdReason, setTdReason] = useState("");
  const [tdErr, setTdErr] = useState<string>();
  const [view, setView] = useState<{ title: string; products: AdminProduct[] } | null>(null);

  const name = (id: string) => shopNames[id] ?? t("Toko #{id}", { id: id.slice(0, 8) });
  const bySeller = useMemo(() => {
    const m = new Map<string, AdminProduct[]>();
    for (const p of all.items ?? []) m.set(p.seller, [...(m.get(p.seller) ?? []), p]);
    return m;
  }, [all.items]);
  const shops = [...bySeller.keys()].sort((a, b) => name(a).localeCompare(name(b)));
  const shown = (all.items ?? []).filter((p) => (!shop || p.seller === shop) && (!q.trim() || p.title.toLowerCase().includes(q.trim().toLowerCase())));
  const selected = shop ? { r: shopRating(bySeller.get(shop) ?? []), n: bySeller.get(shop)?.length ?? 0 } : null;

  async function doTakedown() {
    if (!tdReason.trim()) return setTdErr(t("Alasan wajib diisi."));
    const p = takedown!;
    try {
      await api(`/api/admin/products/${p.id}/takedown`, { method: "POST", body: { reason: tdReason } });
      toast(t("Produk diturunkan dan promosinya diakhiri")); setTakedown(null); setTick((x) => x + 1); onChanged?.();
    } catch (e) { toast(t(e instanceof ApiError ? e.message : "Gagal"), true); }
  }

  return (
    <section aria-labelledby="h-m">
      <h2 id="h-m" className="sr-only">{t("Moderasi produk")}</h2>
      <form className="filters" role="search" onSubmit={(e) => e.preventDefault()}>
        <Field id="mq" label={t("Cari produk")}><input id="mq" type="search" value={q} onChange={(e) => setQ(e.target.value)} /></Field>
        <Field id="ms" label={t("Toko")}>
          <select id="ms" value={shop} onChange={(e) => setShop(e.target.value)}>
            <option value="">{t("Semua toko")}</option>
            {shops.map((s) => <option key={s} value={s}>{name(s)}</option>)}
          </select>
        </Field>
      </form>

      {selected && (
        <div className="card shop-head">
          <div><strong>{name(shop)}</strong> <span className="muted">· {t("{n} produk aktif", { n: selected.n })}</span></div>
          <Stars value={selected.r.avg} count={selected.r.count} size={16} />
          <button className="btn small secondary" onClick={() => setView({ title: t("Ulasan toko {name}", { name: name(shop) }), products: bySeller.get(shop) ?? [] })}>{t("Lihat ulasan toko")}</button>
        </div>
      )}

      {all.loading ? <Skeleton rows={2} h={160} /> : all.error ? (
        <div className="state error" role="alert"><h3>{t("Gagal memuat")}</h3><p>{t(all.error)}</p><button className="btn secondary" onClick={() => setTick((x) => x + 1)}>{t("Coba lagi")}</button></div>
      ) : shown.length === 0 ? <EmptyState title={t("Tidak ada produk")} /> : (
        <ul className="grid admin-grid" style={{ listStyle: "none", padding: 0, margin: 0 }}>
          {shown.map((p) => {
            const sr = shopRating(bySeller.get(p.seller) ?? []);
            return (
              <li key={p.id}>
                <article className="pcard" aria-labelledby={`pt-${p.id}`}>
                  <div className="img" style={{ ["--h" as string]: [...p.title].reduce((a, c) => a + c.charCodeAt(0), 0) % 360 }}>
                    {p.imageUrl ? <SafeImage src={p.imageUrl} alt={t("Gambar produk {name}", { name: p.title })} /> : <span aria-hidden="true">{p.title.slice(0, 1).toUpperCase()}</span>}
                  </div>
                  <div className="body">
                    <div className="badges">
                      {p.promoted && <span className="badge promo">{t("Promosi")}</span>}
                      {p.verified && <span className="badge verified">✓ {t("Terverifikasi")}</span>}
                    </div>
                    <h3 id={`pt-${p.id}`}>{p.title}</h3>
                    <span className="price">{idr(p.priceIdr)}</span>
                    <CampusTag campus={p.campus} />
                    <span className="hint">{p.stock > 0 ? t("Stok tersedia: {n}", { n: p.stock }) : t("Stok habis")}</span>
                    <div className="admin-meta">
                      <span className="hint">{t("Rating produk")}</span>
                      <Stars value={p.rating?.avg ?? 0} count={p.rating?.count ?? 0} size={14} />
                    </div>
                    <div className="admin-meta">
                      <span className="hint">{name(p.seller)}</span>
                      <Stars value={sr.avg} count={sr.count} size={14} />
                    </div>
                    <div className="row" style={{ marginTop: 8 }}>
                      <button className="btn small secondary" onClick={() => setView({ title: t("Ulasan {name}", { name: p.title }), products: [p] })}>{t("Ulasan")}<span className="sr-only"> {p.title}</span></button>
                      <button className="btn small danger" onClick={() => { setTakedown(p); setTdReason(""); setTdErr(undefined); }}>{t("Turunkan")}<span className="sr-only"> {p.title}</span></button>
                    </div>
                  </div>
                </article>
              </li>
            );
          })}
        </ul>
      )}

      <ReviewsDialog target={view} onClose={() => setView(null)} />
      <Confirm open={!!takedown} title={t("Turunkan produk")} confirmLabel={t("Turunkan")} danger onCancel={() => setTakedown(null)} onConfirm={doTakedown}>
        <p>{t("Produk")} <strong>{takedown?.title}</strong> {t("akan disembunyikan dari katalog.")}</p>
        <Field id="tr" label={t("Alasan")} error={tdErr}><textarea id="tr" value={tdReason} onChange={(e) => setTdReason(e.target.value)} required aria-describedby={tdErr ? "tr-err" : undefined} /></Field>
      </Confirm>
    </section>
  );
}

function ReviewsDialog({ target, onClose }: { target: { title: string; products: AdminProduct[] } | null; onClose: () => void }) {
  const t = useT();
  const [state, set] = useState<{ rows?: (Review & { product: string })[]; error?: string; loading: boolean }>({ loading: false });
  useEffect(() => {
    if (!target) return;
    let live = true;
    set({ loading: true });
    Promise.all(target.products.map((p) => api<Review[]>(`/api/products/${p.id}/reviews`).then((rs) => rs.map((r) => ({ ...r, product: p.title })))))
      .then((rs) => live && set({ rows: rs.flat().sort((a, b) => b.createdAt.localeCompare(a.createdAt)), loading: false }))
      .catch((e) => live && set({ loading: false, error: e instanceof ApiError ? e.message : "Gagal" }));
    return () => { live = false; };
  }, [target]);
  const multi = (target?.products.length ?? 0) > 1;
  return (
    <InfoDialog open={!!target} title={target?.title ?? ""} onClose={onClose}>
      <div style={{ marginTop: 12 }}>
        {state.loading ? <Skeleton rows={2} h={64} /> : state.error ? <p className="err" role="alert">{t(state.error)}</p> : !state.rows?.length ? <EmptyState title={t("Belum ada ulasan")} /> : (
          <>
            <RatingSummary reviews={state.rows} />
            <ul className="review-list" style={{ marginTop: 16 }}>
              {state.rows.map((r) => <ReviewCard key={r.id} r={r} sub={multi ? r.product : undefined} />)}
            </ul>
          </>
        )}
      </div>
    </InfoDialog>
  );
}
