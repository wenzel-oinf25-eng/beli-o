"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { markAllNotifsRead, refreshNotifs, useNotifs, type NotifItem as Item } from "@/lib/notif-store";
import { api } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";
import { Icon } from "./icons";

const TEXT: Record<string, string> = {
  ORDER_PLACED: "Pesanan baru #{id} masuk",
  ORDER_ACCEPTED: "Pesanan #{id} diterima penjual",
  ORDER_READY: "Pesanan #{id} siap diambil",
  ORDER_RECEIVED: "Pesanan #{id} sudah diterima pembeli",
  ORDER_CANCELLED: "Pesanan #{id} dibatalkan",
  PAYMENT_REPORTED: "Pembeli melaporkan sudah membayar pesanan #{id}",
  PAYMENT_CONFIRMED: "Pembayaran pesanan #{id} dikonfirmasi penjual",
};

/** Lonceng notifikasi dalam aplikasi untuk pembeli dan penjual. Memeriksa server tiap 30 detik saat tab terlihat. */
export function NotifBell({ role }: { role: "BUYER" | "SELLER" }) {
  const t = useT();
  const lang = useLang();
  const path = usePathname();
  const { items, unread } = useNotifs();
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  const load = useCallback(() => refreshNotifs(), []);
  useEffect(() => { void load(); }, [load, path]);
  useEffect(() => {
    const tick = () => { if (document.visibilityState === "visible") void load(); };
    const id = setInterval(tick, 30000);
    return () => clearInterval(id);
  }, [load]);
  useEffect(() => {
    if (!open) return;
    const down = (e: MouseEvent) => { if (!wrap.current?.contains(e.target as Node)) setOpen(false); };
    const key = (e: KeyboardEvent) => { if (e.key === "Escape") { setOpen(false); btn.current?.focus(); } };
    document.addEventListener("mousedown", down); document.addEventListener("keydown", key);
    return () => { document.removeEventListener("mousedown", down); document.removeEventListener("keydown", key); };
  }, [open]);
  const href = role === "SELLER" ? "/seller" : "/orders";
  const read = async (n: Item) => { if (!n.readAt) { try { await api(`/api/notifications/${n.id}/read`, { method: "POST" }); } catch { /* abaikan */ } void load(); } setOpen(false); };
  const readAll = () => markAllNotifsRead();
  return (
    <div className="menu-wrap bell-wrap" ref={wrap}>
      <button ref={btn} className="icon-btn" aria-haspopup="true" aria-expanded={open} onClick={() => { setOpen(!open); if (!open) void load(); }}>
        <Icon name="bell" size={20} />
        <span className="sr-only">{t("Notifikasi")}{unread > 0 ? `, ${t("{n} belum dibaca", { n: unread })}` : ""}</span>
        {unread > 0 && <span className="count" aria-hidden="true">{unread > 9 ? "9+" : unread}</span>}
      </button>
      {open && (
        <div className="menu notif" role="region" aria-label={t("Notifikasi")}>
          <div className="notif-head"><strong>{t("Notifikasi")}</strong>{unread > 0 && <button className="link-btn" onClick={readAll}>{t("Tandai semua dibaca")}</button>}</div>
          {items.length === 0 ? <p className="hint" style={{ padding: 12 }}>{t("Belum ada notifikasi.")}</p> : (
            <ul className="notif-list">{items.map((n) => (
              <li key={n.id}>
                <Link href={href} className={n.readAt ? "notif-item" : "notif-item unread"} onClick={() => read(n)}>
                  <span>{t(TEXT[n.kind] ?? n.kind, { id: (n.orderId ?? "").slice(0, 8) })}</span>
                  <small className="hint">{new Date(n.createdAt).toLocaleString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })}</small>
                </Link>
              </li>))}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
