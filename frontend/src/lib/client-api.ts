"use client";
import { useCallback, useEffect, useState } from "react";

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public details: { path: string; message: string }[] = []) { super(message); }
}

/** Semua permintaan lewat origin Next.js; `next.config.ts` meneruskan /api/v1/* ke API Go, sehingga cookie sesi HttpOnly milik API Go berlaku di origin yang sama. */
export const API_BASE = "/api/v1";

export async function api<T = unknown>(path: string, init: { method?: string; body?: unknown } = {}): Promise<T> {
  const res = await fetch(API_BASE + path, {
    credentials: "same-origin",
    method: init.method ?? "GET",
    // FormData (unggah berkas) dikirim apa adanya; peramban mengisi Content-Type multipart beserta batasnya.
    headers: init.body !== undefined && !(init.body instanceof FormData) ? { "content-type": "application/json" } : undefined,
    body: init.body === undefined ? undefined : init.body instanceof FormData ? init.body : JSON.stringify(init.body),
  });
  if (res.status === 204) return undefined as T;
  const json = await res.json().catch(() => ({}));
  if (!res.ok) throw new ApiError(res.status, json?.error?.code ?? "ERROR", json?.error?.message ?? "Terjadi kesalahan", json?.error?.details);
  return json.data as T;
}

/** Memuat data GET dengan keadaan loading dan error. `null` berarti jangan memuat. */
export function useApi<T>(path: string | null) {
  const [state, set] = useState<{ data?: T; error?: ApiError; loading: boolean }>({ loading: path !== null });
  const [tick, setTick] = useState(0);
  useEffect(() => {
    if (path === null) return;
    let live = true;
    set((s) => ({ ...s, loading: true, error: undefined }));
    api<T>(path).then(
      (data) => live && set({ data, loading: false }),
      (e) => live && set({ error: e instanceof ApiError ? e : new ApiError(0, "NETWORK", "Tidak dapat terhubung ke server"), loading: false }),
    );
    return () => { live = false; };
  }, [path, tick]);
  const reload = useCallback(() => setTick((t) => t + 1), []);
  return { ...state, reload };
}

export const idr = (n: number) => "Rp" + n.toLocaleString("id-ID");

export const STATUS_LABEL: Record<string, string> = {
  PENDING: "Menunggu", ACCEPTED: "Diproses", READY: "Siap diambil", RECEIVED: "Selesai", CANCELLED: "Dibatalkan",
  ACTIVE: "Aktif", ARCHIVED: "Diarsipkan", TAKEN_DOWN: "Diturunkan", EXPIRED: "Berakhir", APPROVED: "Disetujui", REJECTED: "Ditolak", UNVERIFIED: "Belum terverifikasi",
};
