import { EN } from "./en";
export type Lang = "id" | "en";
/** Terjemahkan teks. Kunci = teks Indonesia (bahasa sumber). Tanpa padanan, teks asli dipakai. Placeholder: {nama}. */
export function translate(lang: Lang, id: string, vars?: Record<string, string | number>): string {
  const s = lang === "en" ? (EN[id] ?? id) : id;
  return vars ? s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? `{${k}}`)) : s;
}
