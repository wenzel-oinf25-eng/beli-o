import { NextResponse } from "next/server";
import { getViewer } from "@/lib/viewer";
import { putBlob } from "@/lib/blob";
import { allow, clientIp } from "@/lib/rate-limit";

export const runtime = "nodejs";

const TYPES: Record<string, string> = { "image/jpeg": "jpg", "image/png": "png", "image/webp": "webp" };
const MAX = 4 * 1024 * 1024; // batas body fungsi Vercel ±4,5 MB

/** POST multipart/form-data dengan field `file`. Hanya penjual dan admin. */
export async function POST(req: Request) {
  const v = await getViewer();
  if (!v) return NextResponse.json({ error: "Belum login" }, { status: 401 });
  if (v.role !== "SELLER" && v.role !== "ADMIN") return NextResponse.json({ error: "Tidak diizinkan" }, { status: 403 });

  if (!allow(`upload:${v.id}:${clientIp(req)}`, 20, 60_000)) return NextResponse.json({ error: "Terlalu banyak unggahan, coba lagi sebentar lagi" }, { status: 429 });

  const form = await req.formData().catch(() => null);
  const file = form?.get("file");
  if (!(file instanceof File)) return NextResponse.json({ error: "Berkas tidak ditemukan" }, { status: 400 });
  const ext = TYPES[file.type];
  if (!ext) return NextResponse.json({ error: "Format harus JPG, PNG, atau WebP" }, { status: 415 });
  if (file.size > MAX) return NextResponse.json({ error: "Ukuran maksimal 4 MB" }, { status: 413 });

  // Jangan percaya file.type dari klien: cek tanda tangan (magic bytes) isi berkas.
  const h = new Uint8Array(await file.slice(0, 12).arrayBuffer());
  const isJpg = h[0] === 0xff && h[1] === 0xd8 && h[2] === 0xff;
  const isPng = h[0] === 0x89 && h[1] === 0x50 && h[2] === 0x4e && h[3] === 0x47;
  const isWebp = h[0] === 0x52 && h[1] === 0x49 && h[2] === 0x46 && h[3] === 0x46 && h[8] === 0x57 && h[9] === 0x45 && h[10] === 0x42 && h[11] === 0x50;
  const okSig = ext === "jpg" ? isJpg : ext === "png" ? isPng : isWebp;
  if (!okSig) return NextResponse.json({ error: "Isi berkas bukan gambar yang valid" }, { status: 415 });

  try {
    const { url } = await putBlob(`products/${v.id}/img.${ext}`, file, file.type);
    return NextResponse.json({ url }, { status: 201 });
  } catch (e) {
    console.error("[upload] gagal:", e);
    const notConfigured = e instanceof Error && e.message === "BLOB_NOT_CONFIGURED";
    return NextResponse.json({ error: notConfigured ? "Penyimpanan gambar belum dikonfigurasi" : "Gagal mengunggah gambar" }, { status: 500 });
  }
}
