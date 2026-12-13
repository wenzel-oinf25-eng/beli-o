/** Pesan galat dari API: teks biasa (Next) atau objek `{message}` / `{code, message}` (backend Go). */
export function errorText(j: unknown, fallback: string): string {
  const e = (j as { error?: unknown } | null)?.error;
  if (typeof e === "string") return e;
  if (e && typeof e === "object" && typeof (e as { message?: unknown }).message === "string") return (e as { message: string }).message;
  return fallback;
}

/** Unggah gambar. `private` hanya untuk dokumen pribadi (mis. KTP): hanya pemilik dan admin yang bisa membuka. */
export async function uploadImage(file: File, purpose: "public" | "private" = "public"): Promise<string> {
  const fd = new FormData();
  fd.append("file", file);
  fd.append("purpose", purpose);
  const res = await fetch("/api/v1/uploads", { method: "POST", body: fd });
  const j = (await res.json().catch(() => ({}))) as { url?: string; data?: { url?: string } };
  const url = j.url ?? j.data?.url;
  if (!res.ok || !url) throw new Error(errorText(j, "Gagal mengunggah gambar"));
  return url;
}
