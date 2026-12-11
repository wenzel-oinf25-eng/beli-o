"use client";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { SafeImage } from "./safe-image";
import type { ProductView } from "./ui";
import { idr } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

/** Banner utama: slide pertama = sambutan, slide berikutnya = produk yang sedang dipromosikan. */
export function HeroCarousel({ latest, promoted }: { latest: ProductView[]; promoted: ProductView[] }) {
  const t = useT();
  const slides = 1 + promoted.length;
  const [i, setI] = useState(0);
  const [paused, setPaused] = useState(false);
  const calm = useRef(false);
  useEffect(() => { calm.current = window.matchMedia("(prefers-reduced-motion: reduce)").matches; }, []);
  useEffect(() => {
    if (slides < 2 || paused) return;
    const h = setInterval(() => { if (!calm.current) setI((x) => (x + 1) % slides); }, 5500);
    return () => clearInterval(h);
  }, [slides, paused]);
  const go = (n: number) => setI(((n % slides) + slides) % slides);
  const idx = Math.min(i, slides - 1);
  return (
    <section className="hero-wrap" aria-roledescription="carousel" aria-label={t("Promo dan penawaran")}
      onMouseEnter={() => setPaused(true)} onMouseLeave={() => setPaused(false)} onFocus={() => setPaused(true)} onBlur={() => setPaused(false)}>
      <div className="hero" role="group" aria-roledescription="slide" aria-label={`${idx + 1} / ${slides}`} key={idx}>
        {idx === 0 ? (
          <>
            <div>
              <span className="eyebrow">{t("Marketplace kampus")}</span>
              <h1 id="hero-h">{t("Belanja di komunitas kampus")}</h1>
              <p>{t("Beli dan jual barang dengan sesama mahasiswa, bertemu di titik temu kampus, tanpa ribet.")}</p>
              <div className="row"><Link className="btn" href="/catalog">{t("Lihat katalog")}</Link><Link className="btn ghost" href="/catalog?verified=true">{t("Penjual terverifikasi")}</Link></div>
            </div>
            <div className="hero-art" aria-hidden="true">
              {latest.slice(0, 3).map((p, k) => (
                <div key={p.id} className={`hero-card c${k}`}>
                  <div className="himg">{p.imageUrl ? <SafeImage src={p.imageUrl} alt="" sizes="200px" /> : <span>{p.title.slice(0, 1).toUpperCase()}</span>}</div>
                  <strong>{p.title}</strong><span>{idr(p.priceIdr)}</span>
                </div>
              ))}
              {latest.length === 0 && <><span>Rp</span><span>✓</span><span>★</span></>}
            </div>
          </>
        ) : (() => {
          const p = promoted[idx - 1];
          return (
            <>
              <div>
                <span className="eyebrow promo-tag">★ {t("Promo")}</span>
                <p className="hero-title">{p.title}</p>
                <p className="hero-price">{idr(p.priceIdr)}</p>
                <p>{p.description ? p.description.slice(0, 110) : t("Produk pilihan penjual kampus yang sedang dipromosikan.")}</p>
                <div className="row"><Link className="btn" href={`/products/${p.id}`}>{t("Lihat produk")}</Link><Link className="btn ghost" href="/catalog">{t("Lihat katalog")}</Link></div>
              </div>
              <div className="promo-art" aria-hidden="true">
                <div className="promo-disc" />
                <div className="promo-img">{p.imageUrl ? <SafeImage src={p.imageUrl} alt="" sizes="320px" /> : <span>{p.title.slice(0, 1).toUpperCase()}</span>}</div>
              </div>
            </>
          );
        })()}
      </div>
      {slides > 1 && (
        <>
          <button type="button" className="hc-arrow prev" onClick={() => go(idx - 1)} aria-label={t("Slide sebelumnya")}>‹</button>
          <button type="button" className="hc-arrow next" onClick={() => go(idx + 1)} aria-label={t("Slide berikutnya")}>›</button>
          <div className="hc-dots" role="group" aria-label={t("Pilih slide")}>
            {Array.from({ length: slides }, (_, k) => <button key={k} type="button" aria-label={`${t("Slide")} ${k + 1}`} aria-current={k === idx} onClick={() => go(k)} />)}
          </div>
        </>
      )}
    </section>
  );
}
