import { cookies } from "next/headers";
import { redirect } from "next/navigation";

export type ViewerRole = "BUYER" | "SELLER" | "ADMIN";
export interface Viewer { id: string; role: ViewerRole; name: string; email: string }

/** Nama cookie sesi yang dipasang API Go (HttpOnly). Frontend tidak pernah membaca isinya selain meneruskannya. */
export const SESSION_COOKIE = "belio_session";

/** Alamat API Go untuk permintaan dari server Next.js (bukan dari peramban). */
export function apiOrigin(): string {
  return (process.env.API_URL ?? "http://localhost:8080").replace(/\/+$/, "");
}

/**
 * Pengguna saat ini di sisi server (untuk menu dan penjagaan halaman). Null bila belum login.
 * Tidak ada akses basis data: token sesi diteruskan ke GET /api/v1/auth/me di API Go.
 */
export async function getViewer(): Promise<Viewer | null> {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) return null;
  try {
    const res = await fetch(`${apiOrigin()}/api/v1/auth/me`, {
      headers: { cookie: `${SESSION_COOKIE}=${token}` },
      cache: "no-store",
    });
    if (!res.ok) return null;
    const { data } = (await res.json()) as { data: Viewer };
    return data;
  } catch {
    return null;
  }
}

/** Penjagaan halaman. Belum login diarahkan ke Login, peran salah ke Beranda. */
export async function requireRole(roles: ViewerRole[], next?: string): Promise<Viewer> {
  const v = await getViewer();
  if (!v) redirect(`/login${next ? `?next=${encodeURIComponent(next)}` : ""}`);
  if (!roles.includes(v.role)) redirect("/?denied=1");
  return v;
}
