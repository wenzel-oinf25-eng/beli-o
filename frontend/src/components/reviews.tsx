"use client";
import type { ReactNode } from "react";
import { Stars } from "./stars";
import { useT } from "@/lib/i18n";

export interface ReviewItemData { id: string; rating: number; comment: string; reply?: string; createdAt: string }

const LEVELS: [number, string][] = [[5, "Sangat bagus"], [4, "Bagus"], [3, "Cukup"], [2, "Kurang"], [1, "Buruk"]];

/** Ringkasan: angka besar, bintang, jumlah ulasan, dan sebaran per bintang. */
export function RatingSummary({ reviews }: { reviews: { rating: number }[] }) {
  const t = useT();
  const n = reviews.length;
  const avg = n ? reviews.reduce((a, r) => a + r.rating, 0) / n : 0;
  return (
    <div className="rsum">
      <div className="rsum-big">
        <strong aria-hidden="true">{n ? avg.toFixed(1) : "-"}</strong>
        <Stars value={avg} count={n ? undefined : 0} size={20} />
        <span className="hint">{t("berdasarkan {n} ulasan", { n })}</span>
      </div>
      <ul className="rsum-bars" aria-label={t("Sebaran rating")}>
        {LEVELS.map(([star, label]) => {
          const c = reviews.filter((r) => r.rating === star).length;
          return (
            <li key={star}>
              <span className="lbl">{t(label)}</span>
              <span className="track" aria-hidden="true"><i style={{ width: `${n ? (c / n) * 100 : 0}%` }} /></span>
              <span className="cnt"><span className="sr-only">{star} {t("bintang")}: </span>{c}</span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

export function useTimeAgo() {
  const t = useT();
  return (iso: string) => {
    const days = Math.floor((Date.now() - new Date(iso).getTime()) / 86_400_000);
    if (days < 1) return t("Hari ini");
    if (days < 30) return t("{n} hari lalu", { n: days });
    if (days < 365) return t("{n} bulan lalu", { n: Math.floor(days / 30) });
    return t("{n} tahun lalu", { n: Math.floor(days / 365) });
  };
}

/** Satu ulasan: avatar inisial, bintang + angka, waktu, komentar, balasan penjual. `extra` untuk tombol/formulir tambahan. */
export function ReviewCard({ r, name, sub, extra }: { r: ReviewItemData; name?: string; sub?: string; extra?: ReactNode }) {
  const t = useT();
  const ago = useTimeAgo();
  const who = name ?? t("Pembeli kampus");
  return (
    <li className="rcard">
      <div className="rcard-head">
        <span className="avatar" aria-hidden="true">{who.slice(0, 1).toUpperCase()}</span>
        <div className="rcard-who">
          <strong>{who}</strong>
          <span className="rcard-stars"><Stars value={r.rating} size={15} /><b>{r.rating.toFixed(1)}</b></span>
          {sub && <span className="hint">{sub}</span>}
        </div>
        <time className="hint" dateTime={r.createdAt}>{ago(r.createdAt)}</time>
      </div>
      <p className="rcard-text">{r.comment || <span className="muted">{t("Tanpa komentar")}</span>}</p>
      {r.reply && <div className="reply"><strong>{t("Balasan penjual")}</strong><p style={{ margin: 0 }}>{r.reply}</p></div>}
      {extra}
    </li>
  );
}
