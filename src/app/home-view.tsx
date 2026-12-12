"use client";
import Link from "next/link";
import { Async, EmptyState, ProductCard, type ProductView, Skeleton } from "@/components/ui";
import { HeroCarousel } from "@/components/hero-carousel";
import { useApi } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

interface Comm { id: string; name: string; location: string }
interface Pt { id: string; name: string; description: string; group?: string }

/** Komunitas/afiliasi yang diikuti pembeli beserta titik temunya. */
function Communities({ role }: { role: "BUYER" | null }) {
  const t = useT();
  const comm = useApi<Comm[]>(role === "BUYER" ? "/api/communities/me" : null);
  const pts = useApi<Pt[]>(role === "BUYER" ? "/api/handover-points" : null);
  if (role !== "BUYER") return (
    <section className="comm-empty" aria-label={t("Komunitas saya")}>
      <strong>{t("Komunitas kampus")}</strong>
      <p style={{ margin: "4px 0 8px" }}>{t("Masuk dengan email kampus (nama@kampus.ac.id) agar otomatis tergabung di komunitas kampus Anda.")}</p>
      <Link className="btn small" href="/login">{t("Masuk")}</Link>
    </section>
  );
  const list = comm.data ?? [];
  if (comm.data && list.length === 0) return (
    <section className="comm-empty" aria-label={t("Komunitas saya")}>
      <strong>{t("Anda belum mengikuti komunitas")}</strong>
      <p style={{ margin: "4px 0 8px" }}>{t("Daftar dengan email kampus (nama@kampus.ac.id) untuk bergabung otomatis, atau cari komunitas di pengaturan.")}</p>
      <Link className="btn small secondary" href="/settings">{t("Buka pengaturan")}</Link>
    </section>
  );
  return (
    <section aria-label={t("Komunitas saya")}>
      <div className="row between"><h2 style={{ margin: 0 }}>{t("Komunitas yang saya ikuti")}</h2><Link href="/settings" className="muted">{t("Kelola")}</Link></div>
      <div className="comm-strip">
        {list.map((c) => {
          const mine = (pts.data ?? []).filter((x) => x.group === c.id);
          return (
            <article key={c.id} className="comm-card">
              <div className="cc-top"><span className="cc-av" aria-hidden="true">{c.name.trim().slice(0, 1).toUpperCase()}</span><div><strong>{c.name}</strong><span className="cc-loc">📍 {c.location}</span></div></div>
              <p className="cc-label">{t("Titik temu")}</p>
              {mine.length > 0 ? <ul className="cc-pts" aria-label={t("Titik temu")}>{mine.map((x) => <li key={x.id} title={x.description}>{x.name}</li>)}</ul> : <p className="muted" style={{ margin: 0, fontSize: 13 }}>{t("Belum ada titik temu")}</p>}
              <Link className="cc-link" href="/catalog">{t("Lihat barang komunitas")} →</Link>
            </article>
          );
        })}
      </div>
    </section>
  );
}

export function HomeView({ role, denied }: { role: "BUYER" | null; denied: boolean }) {
  const t = useT();
  const latest = useApi<{ items: ProductView[] }>("/api/products?pageSize=24");
  const cats = useApi<{ id: string; name: string }[]>("/api/categories");
  const recs = useApi<ProductView[]>(role === "BUYER" ? "/api/recommendations" : null);
  const popular = [...(latest.data?.items ?? [])].filter((p) => (p.rating?.count ?? 0) > 0).sort((a, b) => (b.rating?.count ?? 0) - (a.rating?.count ?? 0)).slice(0, 5);
  return (
    <>
      {denied && <div className="banner bad" role="alert">{t("Halaman itu tidak tersedia untuk peran Anda.")}</div>}
      <HeroCarousel latest={latest.data?.items ?? []} promoted={(latest.data?.items ?? []).filter((p) => p.promoted).slice(0, 4)} />

      <Communities role={role} />

      {cats.data && cats.data.length > 0 && (
        <nav className="chips" aria-label={t("Kategori")}>
          {cats.data.slice(0, 12).map((c) => <Link key={c.id} href={`/catalog?categoryId=${c.id}`}>{c.name}</Link>)}
          {cats.data.length > 12 && <Link href="/catalog" className="more">{t("Semua kategori")}</Link>}
        </nav>
      )}

      <section aria-labelledby="new-h">
        <div className="section-head"><h2 id="new-h">{t("Produk terbaru")}</h2><Link href="/catalog">{t("Lihat semua")}</Link></div>
        <Async s={latest} skeleton={<div className="grid">{[0, 1, 2, 3, 4].map((i) => <div key={i} className="skeleton" style={{ height: 260 }} />)}</div>}
          empty={(d) => (d.items.length === 0 ? <EmptyState title={t("Belum ada produk")}><p>{t("Produk pertama akan muncul di sini.")}</p></EmptyState> : null)}>
          {(d) => <div className="grid">{d.items.slice(0, 5).map((p) => <ProductCard key={p.id} p={p} />)}</div>}
        </Async>
      </section>

      {popular.length > 0 && (
        <section aria-labelledby="pop-h" style={{ marginTop: 32 }}>
          <div className="section-head"><h2 id="pop-h">{t("Paling banyak diulas")}</h2><Link href="/catalog">{t("Lihat semua")}</Link></div>
          <div className="grid">{popular.map((p) => <ProductCard key={p.id} p={p} />)}</div>
        </section>
      )}

      {role === "BUYER" && (
        <section className="card" style={{ marginTop: 32 }} aria-labelledby="rec-h">
          <h2 id="rec-h">{t("Rekomendasi untuk Anda")}</h2>
          <Async s={recs} skeleton={<Skeleton rows={1} h={120} />}
            empty={(d) => (d.length === 0 ? (
              <>
                <p className="muted">{t("Belum ada rekomendasi. Rekomendasi hanya muncul jika Anda mengaktifkan personalisasi dan sudah punya riwayat belanja.")}</p>
                <Link className="btn secondary" href="/settings">{t("Atur di Pengaturan privasi")}</Link>
              </>
            ) : null)}>
            {(d) => <div className="grid">{d.map((p) => <ProductCard key={p.id} p={p} />)}</div>}
          </Async>
        </section>
      )}

      <section className="card" style={{ marginTop: 16 }}>
        <p style={{ margin: 0 }}><span className="badge verified">{t("✓ Terverifikasi")}</span> {t("Penjual kampus yang sudah diverifikasi admin.")}</p>
      </section>
    </>
  );
}
