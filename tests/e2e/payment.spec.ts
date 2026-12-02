import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

// Butuh data dari `npm run db:seed` (akun demo). Pembayaran bersifat simulasi.
async function login(page: Page, email: string) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(process.env.SEED_DEMO_PASSWORD ?? "demo12345");
  await page.getByRole("button", { name: "Masuk" }).click();
  await page.waitForURL((u) => !u.pathname.startsWith("/login"));
}

test("QRIS simulasi: pembeli lapor bayar, penjual konfirmasi, keduanya diberi notifikasi", async ({ browser }) => {
  const b = await (await browser.newContext()).newPage();
  const s = await (await browser.newContext()).newPage();
  await login(s, "sari@kampus.ac.id");
  const mine = await (await s.request.get("/api/seller/products")).json();
  const pid = (mine.data.items ?? mine.data).find((p: { status: string }) => p.status === "ACTIVE").id;

  await login(b, "bima@kampus.ac.id");
  expect((await b.request.post("/api/cart/items", { data: { itemId: pid, quantity: 1 } })).ok()).toBeTruthy();
  await b.goto("/checkout");
  await b.getByLabel("QRIS (simulasi)").check();
  await b.getByRole("button", { name: "Buat pesanan" }).click();
  await b.goto("/orders");
  await expect(b.getByRole("img", { name: /Kode QR pembayaran simulasi/ })).toBeVisible();
  const r = await new AxeBuilder({ page: b }).withTags(["wcag2a", "wcag2aa"]).analyze();
  expect(r.violations.map((v) => v.id)).toEqual([]);
  await b.getByRole("button", { name: "Saya sudah bayar" }).first().click();
  await expect(b.getByText("Menunggu konfirmasi penjual").first()).toBeVisible();

  await s.goto("/seller");
  await s.getByRole("tab", { name: "Pesanan masuk" }).click();
  await s.getByRole("button", { name: /Notifikasi/ }).click();
  await expect(s.getByText(/Pembeli melaporkan sudah membayar/).first()).toBeVisible();
  await s.keyboard.press("Escape");
  await s.getByRole("button", { name: "Konfirmasi pembayaran" }).first().click();

  await b.reload();
  await b.getByRole("button", { name: /Notifikasi/ }).click();
  await expect(b.getByText(/dikonfirmasi penjual/).first()).toBeVisible();
  await expect(b.getByText("Pembayaran terkonfirmasi").first()).toBeVisible();
});
