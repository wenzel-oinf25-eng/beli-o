import type { Metadata } from "next";
import Link from "next/link";
import type { ReactNode } from "react";
import { headers } from "next/headers";
import { BackButton } from "@/components/back-button";
import { Nav, SearchBox } from "@/components/nav";
import { Splash } from "@/components/splash";
import localFont from "next/font/local";
import { getLang, getT, getTheme } from "@/lib/i18n-server";
import { LangProvider } from "@/lib/i18n";
import { getViewer } from "@/lib/viewer";
import "./globals.css";

export const metadata: Metadata = { title: { default: "Beli-O", template: "%s | Beli-O" }, description: "Marketplace komunitas kampus" };
export const dynamic = "force-dynamic";

const head = localFont({ src: "./fonts/bricolage-grotesque-latin-800-normal.woff2", weight: "800", variable: "--f-head", display: "swap" });
const body = localFont({
  src: [{ path: "./fonts/figtree-latin-400-normal.woff2", weight: "400" }, { path: "./fonts/figtree-latin-600-normal.woff2", weight: "600" }],
  variable: "--f-body", display: "swap",
});

export default async function RootLayout({ children }: { children: ReactNode }) {
  const viewer = await getViewer();
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const lang = await getLang(); const theme = await getTheme(); const t = await getT();
  return (
    <html lang={lang} data-theme={theme ?? undefined} suppressHydrationWarning className={`${head.variable} ${body.variable}`}>
      <head>
        <script nonce={nonce} dangerouslySetInnerHTML={{ __html: "try{if(sessionStorage.getItem('belio-splash')==='1')document.documentElement.setAttribute('data-splash','done')}catch(e){}" }} />
        <noscript><style>{".splash{display:none!important}"}</style></noscript>
      </head>
      <body>
        <LangProvider lang={lang}>
        <Splash label={t("Memuat…")} />
        <a className="skip" href="#isi">{t("Lewati ke konten")}</a>
        <header className="site-header">
          <div className="bar">
            <Link className="logo" href={viewer?.role === "SELLER" ? "/seller" : viewer?.role === "ADMIN" ? "/admin" : "/"}>Beli-O</Link>
            {(!viewer || viewer.role === "BUYER") && <SearchBox />}
            <Nav theme={theme} user={viewer ? { name: viewer.name, email: viewer.email, role: viewer.role } : null} />
          </div>
        </header>
        <main id="isi"><BackButton />{children}</main>
        <footer className="site-footer">
          <div className="bar"><Link href="/settings">{t("Kebijakan privasi")}</Link><span>{t("Bantuan")}</span><span>{t("Beli-O, proyek kuliah")}</span></div>
        </footer>
        </LangProvider>
      </body>
    </html>
  );
}
