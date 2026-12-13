"use client";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { describe, Field } from "@/components/ui";
import { api, ApiError } from "@/lib/client-api";
import { useT } from "@/lib/i18n";

export function LoginForm() {
  const t = useT();
  const router = useRouter();
  const sp = useSearchParams();
  const [error, setError] = useState<string>();
  const [busy, setBusy] = useState(false);
  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true); setError(undefined);
    try {
      await api("/auth/login", { method: "POST", body: { email: String(f.get("email")), password: String(f.get("password")) } });
    } catch (err) {
      setBusy(false);
      return setError(err instanceof ApiError && err.status === 429 ? t("Terlalu banyak percobaan. Coba lagi sebentar lagi.") : t("Email atau password salah, atau email belum diverifikasi."));
    }
    setBusy(false);
    const next = sp.get("next");
    router.push(next && next.startsWith("/") ? next : "/");
    router.refresh();
  }
  return (
    <div className="card narrow">
      <h1>{t("Masuk")}</h1>
      {sp.get("verified") && <div className="banner" role="status">{t("Email terverifikasi. Silakan masuk.")}</div>}
      {error && <div className="banner bad" role="alert">{error}</div>}
      <form onSubmit={submit} noValidate={false}>
        <Field id="email" label={t("Email")}><input id="email" name="email" type="email" autoComplete="email" required {...describe("email")} /></Field>
        <Field id="password" label={t("Password")}><input id="password" name="password" type="password" autoComplete="current-password" required /></Field>
        <button className="btn" disabled={busy} style={{ width: "100%" }}>{busy ? t("Memproses…") : t("Masuk")}</button>
      </form>
      <p style={{ marginTop: 16 }}>{t("Belum punya akun?")} <Link href="/register">{t("Daftar")}</Link></p>
    </div>
  );
}
