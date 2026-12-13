"use client";
import { useId, useState } from "react";
import { idr } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export interface ChartPoint { label: string; value: number }

const W = 640, H = 240, L = 54, R = 12, T = 14, B = 30;
const compact = (n: number) => (n >= 1e6 ? `${+(n / 1e6).toFixed(1)}jt` : n >= 1e3 ? `${Math.round(n / 1e3)}rb` : String(n));
function niceMax(v: number) {
  if (v <= 0) return 100_000;
  const p = 10 ** Math.floor(Math.log10(v));
  return Math.ceil(v / p) * p;
}

/** Grafik garis + area pemasukan (SVG, tanpa pustaka). Tooltip muncul saat kursor/sentuhan; tabel tersembunyi untuk pembaca layar. */
export function IncomeChart({ title, series, points }: { title: string; series: string; points: ChartPoint[] }) {
  const t = useT();
  const gid = useId();
  const [active, setActive] = useState<number | null>(null);
  const n = points.length;
  const max = niceMax(Math.max(0, ...points.map((p) => p.value)));
  const x = (i: number) => L + (n <= 1 ? (W - L - R) / 2 : (i * (W - L - R)) / (n - 1));
  const y = (v: number) => T + (1 - v / max) * (H - T - B);
  const pts = points.map((p, i) => [x(i), y(p.value)] as const);
  const line = pts.map(([px, py], i) => {
    if (i === 0) return `M${px},${py}`;
    const [qx, qy] = pts[i - 1];
    const mx = (qx + px) / 2;
    return `C${mx},${qy} ${mx},${py} ${px},${py}`;
  }).join(" ");
  const area = pts.length ? `${line} L${pts[n - 1][0]},${H - B} L${pts[0][0]},${H - B} Z` : "";
  const ticks = [0, 1, 2, 3, 4].map((k) => (max * k) / 4);
  const step = Math.max(1, Math.ceil(n / 6));
  const total = points.reduce((a, p) => a + p.value, 0);
  const a = active !== null ? points[active] : null;
  const onMove = (e: React.PointerEvent<SVGSVGElement>) => {
    const r = e.currentTarget.getBoundingClientRect();
    const vx = ((e.clientX - r.left) / r.width) * W;
    let best = 0;
    for (let i = 1; i < n; i++) if (Math.abs(x(i) - vx) < Math.abs(x(best) - vx)) best = i;
    setActive(best);
  };
  return (
    <figure className="chart card" style={{ margin: 0 }}>
      <figcaption className="row between">
        <div><span className="hint">{title}</span><strong className="chart-total">{idr(total)}</strong></div>
        <span className="chart-legend"><i aria-hidden="true" />{series}</span>
      </figcaption>
      <div className="chart-box">
        <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={`${title}: ${idr(total)}`} onPointerMove={onMove} onPointerLeave={() => setActive(null)} onPointerDown={onMove}>
          <defs><linearGradient id={gid} x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="currentColor" stopOpacity=".35" /><stop offset="1" stopColor="currentColor" stopOpacity="0" /></linearGradient></defs>
          {ticks.map((v) => (
            <g key={v}><line className="grid-l" x1={L} x2={W - R} y1={y(v)} y2={y(v)} /><text className="axis" x={L - 8} y={y(v) + 4} textAnchor="end">{compact(v)}</text></g>
          ))}
          {points.map((p, i) => i % step === 0 && <text key={i} className="axis" x={x(i)} y={H - 8} textAnchor="middle">{p.label}</text>)}
          {n > 0 && <><path d={area} fill={`url(#${gid})`} className="area" /><path d={line} className="line" fill="none" /></>}
          {a && <><line className="cursor" x1={x(active!)} x2={x(active!)} y1={T} y2={H - B} /><circle className="dot" cx={x(active!)} cy={y(a.value)} r="5" /></>}
        </svg>
        {a && (
          <div className="chart-tip" style={{ left: `${(x(active!) / W) * 100}%`, top: `${(y(a.value) / H) * 100}%` }} aria-hidden="true">
            <span>{a.label}</span><strong>{idr(a.value)}</strong>
          </div>
        )}
      </div>
      <table className="sr-only">
        <caption>{title}</caption>
        <thead><tr><th scope="col">{t("Periode")}</th><th scope="col">{series}</th></tr></thead>
        <tbody>{points.map((p, i) => <tr key={i}><th scope="row">{p.label}</th><td>{idr(p.value)}</td></tr>)}</tbody>
      </table>
    </figure>
  );
}

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
export const monthLabel = (d: Date) => MONTHS[d.getMonth()];
export const dayLabel = (d: Date) => `${d.getDate()} ${MONTHS[d.getMonth()]}`;
