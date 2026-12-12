"use client";
import { usePathname, useRouter } from "next/navigation";
import { Icon } from "./icons";
import { useT } from "@/lib/i18n";

const ROOTS = ["/", "/seller", "/admin", "/login", "/register"];

/** Tombol kembali di pojok kiri atas. Memakai riwayat peramban; bila tidak ada, ke beranda. */
export function BackButton() {
  const t = useT();
  const router = useRouter();
  const path = usePathname();
  if (ROOTS.includes(path)) return null;
  const back = () => { if (window.history.length > 1) router.back(); else router.push("/"); };
  return <button type="button" className="back-btn" onClick={back} aria-label={t("Kembali")}><Icon name="back" size={20} /><span>{t("Kembali")}</span></button>;
}
