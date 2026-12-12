"use client";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { api } from "@/lib/client-api";
import { orderBadge, useNotifs } from "@/lib/notif-store";
import { useT } from "@/lib/i18n";
import { useChatUnread, useTodoCount } from "@/lib/badges";
import { Icon } from "./icons";
import { NotifBell } from "./notif-bell";
import { LangSwitch, ThemeToggle } from "./prefs";
import { type MenuUser, UserMenu } from "./user-menu";

type Role = "BUYER" | "SELLER" | "ADMIN";
type L = { href: string; label: string; icon: string };
const LINKS: Record<Role | "VISITOR", L[]> = {
  VISITOR: [{ href: "/", label: "Beranda", icon: "home" }, { href: "/catalog", label: "Katalog", icon: "grid" }, { href: "/about", label: "Tentang", icon: "info" }],
  BUYER: [{ href: "/", label: "Beranda", icon: "home" }, { href: "/catalog", label: "Katalog", icon: "grid" }, { href: "/orders", label: "Pesanan", icon: "receipt" }, { href: "/chat", label: "Chat", icon: "chat" }, { href: "/about", label: "Tentang", icon: "info" }],
  SELLER: [{ href: "/seller", label: "Dashboard", icon: "chart" }, { href: "/seller/products/new", label: "Tambah produk", icon: "plus" }, { href: "/seller/promotions", label: "Promosi", icon: "tag" }, { href: "/chat", label: "Chat", icon: "chat" }, { href: "/about", label: "Tentang", icon: "info" }],
  ADMIN: [{ href: "/admin", label: "Dashboard", icon: "chart" }, { href: "/about", label: "Tentang", icon: "info" }],
};
const EXACT = ["/", "/admin", "/seller"];

export function Nav({ user, theme }: { user: MenuUser | null; theme: "light" | "dark" | null }) {
  const t = useT();
  const path = usePathname();
  const role = user?.role ?? null;
  const [count, setCount] = useState(0);
  const todo = useTodoCount(role, path);
  const chatUnread = useChatUnread(role, path);
  const badge = Math.max(orderBadge(role, useNotifs().items), todo);
  useEffect(() => {
    if (role !== "BUYER") return;
    api<{ items: unknown[] }>("/api/cart").then((c) => setCount(c.items.length), () => setCount(0));
  }, [role, path]);
  const current = (h: string) => (EXACT.includes(h) ? path === h : path === h || path.startsWith(h + "/"));
  return (
    <nav className="nav" aria-label={t("Menu utama")}>
      <div className="nav-links">
      {LINKS[role ?? "VISITOR"].map((l) => {
        const n = l.href === "/chat" ? chatUnread : (role === "BUYER" ? l.href === "/orders" : l.href === "/seller") ? badge : 0;
        return (
          <Link key={l.href} href={l.href} className="nav-link" aria-current={current(l.href) ? "page" : undefined}><Icon name={l.icon} size={20} /><span>{t(l.label)}</span>{n > 0 && <><span className="count" aria-hidden="true">{n > 9 ? "9+" : n}</span><span className="sr-only">, {t("{n} baru", { n })}</span></>}</Link>
        );
      })}
      </div>
      <div className="nav-tools">
      <LangSwitch /><ThemeToggle initial={theme} />
      {role === "BUYER" && (
        <Link href="/cart" className="nav-link cart" aria-current={current("/cart") ? "page" : undefined}>
          <Icon name="cart" size={20} /><span className="sr-only">{t("Keranjang")}{count ? ", " + t("{n} barang", { n: count }) : ""}</span>
          {count > 0 && <span className="count" aria-hidden="true">{count}</span>}
        </Link>
      )}
      {(role === "BUYER" || role === "SELLER") && <NotifBell role={role} />}
      {user ? <UserMenu user={user} /> : (
        <>
          <Link href="/login" className="nav-link">{t("Masuk")}</Link>
          <Link href="/register" className="btn small accent">{t("Daftar")}</Link>
        </>
      )}
      </div>
    </nav>
  );
}

export function SearchBox() {
  const t = useT();
  const router = useRouter();
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const k = (e: KeyboardEvent) => {
      const t = e.target as HTMLElement;
      if (e.key === "/" && !/INPUT|TEXTAREA|SELECT/.test(t.tagName) && !t.isContentEditable) { e.preventDefault(); ref.current?.focus(); }
    };
    document.addEventListener("keydown", k);
    return () => document.removeEventListener("keydown", k);
  }, []);
  return (
    <form className="search" role="search" onSubmit={(e) => { e.preventDefault(); router.push(`/catalog?q=${encodeURIComponent(String(new FormData(e.currentTarget).get("q") ?? ""))}`); }}>
      <label className="sr-only" htmlFor="q">{t("Cari produk di kampus")}</label>
      <Icon name="search" size={18} />
      <input ref={ref} id="q" name="q" type="search" placeholder={t("Cari produk di kampus (tekan /)")} />
    </form>
  );
}
