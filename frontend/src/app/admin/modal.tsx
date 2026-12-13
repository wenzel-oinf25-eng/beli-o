"use client";
import { type ReactNode, useEffect, useRef } from "react";
import { useT } from "@/lib/i18n";

/** Dialog informasi (hanya tombol tutup). Memakai <dialog> bawaan agar fokus dan Esc ditangani peramban. */
export function InfoDialog({ open, title, onClose, children }: { open: boolean; title: string; onClose: () => void; children: ReactNode }) {
  const t = useT();
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal();
    if (!open && d.open) d.close();
  }, [open]);
  return (
    <dialog ref={ref} onClose={onClose} aria-labelledby="info-dlg-title" className="wide">
      <div className="row between"><h2 id="info-dlg-title" style={{ margin: 0 }}>{title}</h2><button className="btn small secondary" onClick={onClose}>{t("Tutup")}</button></div>
      {open && children}
    </dialog>
  );
}
