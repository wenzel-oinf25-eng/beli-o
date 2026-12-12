"use client";
import { useEffect, useState } from "react";
import { api } from "./client-api";

export interface TodoOrder { status: string; paymentMethod: string; paymentStatus: string }

/** Pesanan yang masih menunggu tindakan pengguna (tetap menyala sampai ditangani, tidak hilang saat dibuka). */
export function todoCount(role: string | null | undefined, orders: TodoOrder[]) {
  if (role === "SELLER") return orders.filter((o) => o.status !== "CANCELLED" && (o.paymentStatus === "REPORTED" || o.status === "PENDING" || o.status === "ACCEPTED")).length;
  if (role === "BUYER") return orders.filter((o) => o.status !== "CANCELLED" && o.status !== "RECEIVED" && (o.status === "READY" || (o.paymentMethod !== "COD" && o.paymentStatus === "UNPAID"))).length;
  return 0;
}

function usePoll<T>(enabled: boolean, load: () => Promise<T>, initial: T, deps: unknown[], ms = 20000) {
  const [v, setV] = useState<T>(initial);
  useEffect(() => {
    if (!enabled) { setV(initial); return; }
    let live = true;
    const go = () => { if (document.visibilityState === "visible") load().then((x) => { if (live) setV(x); }, () => {}); };
    go();
    const i = setInterval(go, ms);
    return () => { live = false; clearInterval(i); };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enabled, ...deps]);
  return v;
}

export function useTodoCount(role: string | null | undefined, path: string) {
  const on = role === "BUYER" || role === "SELLER";
  return usePoll(on, async () => todoCount(role, (await api<{ items: TodoOrder[] }>("/api/orders?pageSize=50")).items), 0, [role, path]);
}
export function useChatUnread(role: string | null | undefined, path: string) {
  const on = role === "BUYER" || role === "SELLER";
  return usePoll(on, async () => (await api<{ unread: number }>("/api/chat/unread")).unread, 0, [role, path], 15000);
}
