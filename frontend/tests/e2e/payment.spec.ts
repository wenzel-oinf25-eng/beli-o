import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { BUYER, login, mutating, SELLER, settle } from "./helpers";

// Pembayaran bersifat simulasi. Data dari seed Go.

test("QRIS simulasi: pembeli lapor bayar, penjual konfirmasi, keduanya diberi notifikasi", async ({ browser }) => {
  test.setTimeout(180_000); // server dev mengompilasi route saat pertama dipakai
  const slow = { timeout: 30_000 };
  const b = await (await browser.newContext()).newPage();
  const s = await (await browser.newContext()).newPage();
  await login(s, SELLER);
  const mine = await (await s.request.get("/api/v1/seller/products")).json();
  const pid = mine.data.find((p: { status: string; stock: number }) => p.status === "ACTIVE" && p.stock > 1).id;

  await login(b, BUYER);
  await b.request.delete("/api/v1/cart", mutating); // keranjang bersih supaya tes bisa diulang
  expect((await b.request.post("/api/v1/cart/items", { data: { itemId: pid, quantity: 1 }, ...mutating })).ok()).toBeTruthy();
  await b.goto("/checkout");
  await b.getByLabel("Kirim ke alamat").check();
  await b.getByLabel("Alamat pengantaran").fill("Jl. Mawar 1, Surabaya");
  await b.getByLabel("QRIS", { exact: true }).check();
  await b.locator("label.prov", { hasText: "DANA" }).click();
  await b.getByRole("button", { name: "Buat pesanan" }).click();
  await b.goto("/orders");
  await expect(b.getByRole("img", { name: /Kode QR pembayaran simulasi/ })).toBeVisible(slow);
  await settle(b);
  const r = await new AxeBuilder({ page: b }).withTags(["wcag2a", "wcag2aa"]).analyze();
  expect(r.violations.map((v) => v.id)).toEqual([]);
  const [report] = await Promise.all([
    b.waitForResponse((r) => r.url().includes("/report-payment"), slow),
    b.getByRole("button", { name: "Saya sudah bayar" }).first().click(),
  ]);
  expect(report.status(), await report.text()).toBe(200);
  await expect(b.getByText("Menunggu konfirmasi penjual").first()).toBeVisible(slow);

  await s.goto("/seller");
  await s.getByRole("tab", { name: "Pesanan masuk" }).click();
  await s.getByRole("button", { name: /Notifikasi/ }).click();
  await expect(s.getByText(/Pembeli melaporkan sudah membayar/).first()).toBeVisible(slow);
  await s.keyboard.press("Escape");
  const [confirm] = await Promise.all([
    s.waitForResponse((r) => r.url().includes("/confirm-payment"), slow),
    s.getByRole("button", { name: "Konfirmasi pembayaran" }).first().click(),
  ]);
  expect(confirm.status(), await confirm.text()).toBe(200);

  await b.reload();
  await b.getByRole("button", { name: /Notifikasi/ }).click();
  await expect(b.getByText(/dikonfirmasi penjual/).first()).toBeVisible(slow);
  await expect(b.getByText("Pembayaran terkonfirmasi").first()).toBeVisible(slow);
});
