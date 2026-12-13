import type { Metadata } from "next";
import Link from "next/link";
import { Icon } from "@/components/icons";
import { getT } from "@/lib/i18n-server";

export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Tentang Beli-O") }; }

export default async function Page() {
  const t = await getT();
  const blocks: [string, string, string][] = [
    ["shop", "Apa itu Beli-O?", "Beli-O adalah marketplace khusus lingkungan kampus. Mahasiswa dan staf dapat jual beli barang dengan aman, dekat, dan terpercaya."],
    ["user", "Komunitas kampus", "Saat mendaftar dengan email kampus (nama@kampus.ac.id), Anda otomatis bergabung ke komunitas kampus tersebut. Setiap barang memiliki tag lokasi sehingga mudah dibedakan antara barang komunitas kampus dan barang umum."],
    ["tag", "Titik temu", "Serah terima dilakukan di titik temu yang disepakati di area kampus, jadi tidak perlu bertemu di tempat asing."],
    ["shield", "Penjual terverifikasi", "Penjual dapat mengajukan verifikasi dengan data toko dan identitas. Admin memeriksa dulu sebelum lencana verifikasi diberikan."],
    ["receipt", "Pembayaran", "Pilih COD, transfer, atau QRIS. Pembayaran transfer dan QRIS di sini masih simulasi untuk keperluan demo."],
    ["chat", "Ulasan dan chat", "Beri rating dan ulasan setelah barang diterima. Tanyakan detail barang langsung ke penjual lewat fitur chat."],
  ];
  const steps = ["Cari barang di katalog", "Masukkan ke keranjang dan checkout", "Bayar dan tunggu penjual menyiapkan", "Ambil di titik temu, konfirmasi, lalu beri ulasan"];
  return (
    <>
      <section className="about-hero">
        <p className="eyebrow">{t("Tentang Beli-O")}</p>
        <h1>{t("Jual beli kampus yang aman, dekat, dan terpercaya.")}</h1>
        <p>{t("Beli-O adalah marketplace khusus lingkungan kampus. Mahasiswa dan staf dapat jual beli barang dengan aman, dekat, dan terpercaya.")}</p>
        <div className="row"><Link className="btn accent" href="/catalog">{t("Mulai belanja")}</Link></div>
      </section>
      <div className="about-grid">
        {blocks.map(([ic, h, b]) => <section key={h} className="about-card"><span className="ab-ic" aria-hidden="true"><Icon name={ic} size={22} /></span><h3>{t(h)}</h3><p>{t(b)}</p></section>)}
      </div>
      <h2>{t("Cara kerja")}</h2>
      <ol className="about-steps">{steps.map((s, i) => <li key={s}><span className="n" aria-hidden="true">{i + 1}</span>{t(s)}</li>)}</ol>
    </>
  );
}
