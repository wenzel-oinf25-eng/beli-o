"use client";
import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "@/lib/client-api";
import { useLang, useT } from "@/lib/i18n";

interface Conv { with: string; name: string; last: { body: string; mine: boolean; createdAt: string }; unread: number }
interface Thread { with: { id: string; name: string }; items: { id: string; body: string; mine: boolean; createdAt: string }[] }

function Pane({ id, hint }: { id: string; hint?: string }) {
  const t = useT();
  const lang = useLang();
  const [th, setTh] = useState<Thread | null>(null);
  const [text, setText] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const end = useRef<HTMLDivElement>(null);
  const load = useCallback(async () => { try { setTh(await api<Thread>(`/api/chat/${id}`)); setErr(""); } catch (e) { setErr(e instanceof ApiError && e.status >= 500 ? t("Chat belum siap di server. Pastikan migrasi database chat sudah dijalankan.") : t(e instanceof ApiError ? e.message : "Gagal")); } }, [id, t]);
  useEffect(() => { setTh(null); void load(); const i = setInterval(load, 5000); return () => clearInterval(i); }, [load]);
  useEffect(() => { end.current?.scrollIntoView({ block: "end" }); }, [th?.items.length]);
  const send = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!text.trim()) return;
    setBusy(true);
    try { await api(`/api/chat/${id}`, { method: "POST", body: { body: text } }); setText(""); await load(); }
    catch (er) { setErr(t(er instanceof ApiError ? er.message : "Gagal")); }
    finally { setBusy(false); }
  };
  const fmt = (d: string) => new Date(d).toLocaleString(lang === "en" ? "en-GB" : "id-ID", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
  return (
    <section className="chat-pane" aria-label={t("Percakapan")}>
      {(() => { const nm = th?.with.name ?? hint ?? t("Pengguna"); return <header className="chat-head"><span className="av" aria-hidden="true">{nm.slice(0, 1).toUpperCase()}</span><div><strong>{nm}</strong><small>{t("Anda sedang chat dengan")} {nm}</small></div></header>; })()}
      <div className="chat-msgs" role="log" aria-live="polite">
                {th && th.items.length === 0 && <div className="chat-empty"><span aria-hidden="true">💬</span><p>{t("Belum ada pesan. Tulis pesan pertama Anda.")}</p></div>}
        {th?.items.map((m) => <div key={m.id} className={m.mine ? "bubble me" : "bubble"}>{m.body}<time>{fmt(m.createdAt)}</time></div>)}
        <div ref={end} />
      </div>
      {err && <p className="banner bad" role="alert" style={{ margin: 8 }}>{err}</p>}
      <form className="chat-form" onSubmit={send}>
        <label className="sr-only" htmlFor="chat-input">{t("Pesan")}</label>
        <input id="chat-input" value={text} maxLength={1000} placeholder={t("Tulis pesan…")} onChange={(e) => setText(e.target.value)} autoComplete="off" />
        <button className="btn small" disabled={busy || !text.trim()}>{t("Kirim")}</button>
      </form>
    </section>
  );
}

export function ChatView() {
  const t = useT();
  const to = useSearchParams().get("to");
  const [convs, setConvs] = useState<Conv[] | null>(null);
  const [sel, setSel] = useState<string | null>(to);
  const load = useCallback(async () => { try { setConvs((await api<{ items: Conv[] }>("/api/chat")).items); } catch { setConvs([]); } }, []);
  useEffect(() => { void load(); const i = setInterval(load, 8000); return () => clearInterval(i); }, [load]);
  useEffect(() => { if (to) setSel(to); }, [to]);
  return (
    <>
      <h1>{t("Chat")}</h1>
      <div className="chat">
        <nav className="chat-list" aria-label={t("Daftar percakapan")}>
          {convs && convs.length === 0 && <p className="muted" style={{ padding: 14 }}>{t("Belum ada percakapan. Mulai dari halaman produk atau pesanan dengan tombol Chat.")}</p>}
          {convs?.map((c) => (
            <button key={c.with} aria-current={sel === c.with} onClick={() => { setSel(c.with); void load(); }}>
              <span className="av" aria-hidden="true">{c.name.slice(0, 1).toUpperCase()}</span><span className="cl-body"><strong>{c.name}</strong><span className="last">{c.last.mine ? `${t("Anda")}: ` : ""}{c.last.body}</span></span>{c.unread > 0 && <span className="unread" aria-label={t("{n} baru", { n: c.unread })}>{c.unread}</span>}
            </button>
          ))}
        </nav>
        {sel ? <Pane key={sel} id={sel} hint={convs?.find((c) => c.with === sel)?.name} /> : <div className="chat-pane chat-empty-pane"><div className="chat-empty"><span aria-hidden="true">💬</span><p>{t("Pilih percakapan di samping.")}</p></div></div>}
      </div>
    </>
  );
}
