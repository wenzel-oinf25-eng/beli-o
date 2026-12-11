"use client";
import { useEffect, useState } from "react";

/** Layar pembuka: tampil dari HTML server (sebelum hydrate), hilang setelah halaman siap. Hanya sekali per sesi tab. */
export function Splash({ label }: { label: string }) {
  const [phase, setPhase] = useState<"show" | "fade" | "gone">("show");
  useEffect(() => {
    let seen = false;
    try { seen = sessionStorage.getItem("belio-splash") === "1"; sessionStorage.setItem("belio-splash", "1"); } catch { /* abaikan */ }
    if (seen) { setPhase("gone"); return; }
    const calm = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const started = performance.now();
    const finish = () => {
      const wait = Math.max(0, (calm ? 300 : 1300) - (performance.now() - started));
      setTimeout(() => { setPhase("fade"); setTimeout(() => setPhase("gone"), 450); }, wait);
    };
    if (document.readyState === "complete") finish(); else window.addEventListener("load", finish, { once: true });
    return () => window.removeEventListener("load", finish);
  }, []);
  if (phase === "gone") return null;
  return (
    <div className={`splash${phase === "fade" ? " out" : ""}`} role="status" aria-live="polite" aria-label={label}>
      <div className="splash-box">
        <div className="splash-ring" aria-hidden="true"><span className="splash-logo">B</span></div>
        <strong className="splash-name">Beli-O</strong>
        <div className="splash-bar" aria-hidden="true"><i /></div>
        <span className="sr-only">{label}</span>
      </div>
    </div>
  );
}
