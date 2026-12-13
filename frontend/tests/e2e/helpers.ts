import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";

// E2E berjalan terhadap Next.js yang meneruskan /api/v1/* ke API Go (PostgreSQL asli, data dari `/seed` atau cmd/seed).
export const PW = process.env.SEED_PASSWORD ?? "demo-lokal-12345";
export const ORIGIN = process.env.E2E_BASE_URL ?? "http://localhost:3000";
export const slow = { timeout: 30_000 };

/** API Go menolak permintaan pengubah tanpa header Origin yang cocok (CSRF); peramban mengirimnya otomatis, klien API Playwright tidak. */
export const mutating = { headers: { Origin: ORIGIN } };

export async function login(page: Page, email: string, password: string = PW) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Masuk" }).click();
  await page.waitForURL((u) => !u.pathname.startsWith("/login"), slow);
}

/** Animasi masuk halaman membuat axe membaca warna setengah transparan; tunggu sampai semua animasi selesai. */
export async function settle(page: Page) {
  await page
    .waitForFunction(() => document.getAnimations().every((a) => a.playState !== "running" || a.effect?.getComputedTiming().iterations === Infinity), undefined, { timeout: 5_000 })
    .catch(() => undefined);
}

export async function noA11yViolations(page: Page) {
  await settle(page);
  const r = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa"]).analyze();
  expect(r.violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`)).toEqual([]);
}

export const ADMIN = "admin@belio.test";
export const BUYER = "bima@kampus.ac.id";
export const SELLER = "sari@kampus.ac.id";
export const SELLER2 = "rudi@kampus.ac.id";
