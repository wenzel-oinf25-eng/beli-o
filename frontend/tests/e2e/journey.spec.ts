import { expect, test } from "@playwright/test";
import { ADMIN, BUYER, login, noA11yViolations, SELLER } from "./helpers";

test("beranda dan katalog tampil dan aksesibel untuk pengunjung", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1, name: "Belanja di komunitas kampus" })).toBeVisible();
  await noA11yViolations(page);
  await page.goto("/catalog");
  await expect(page.getByRole("link", { name: "Lampu Belajar LED" })).toBeVisible();
  await noA11yViolations(page);
});

test("halaman terlindung mengarahkan ke login, dan peran salah ke beranda", async ({ page }) => {
  await page.goto("/cart");
  await expect(page).toHaveURL(/\/login\?next=%2Fcart/);
  await login(page, BUYER);
  await page.goto("/seller");
  await expect(page).toHaveURL(/denied=1/);
});

test("perjalanan pembeli: tambah ke keranjang, checkout titik temu, lihat pesanan", async ({ page }) => {
  await login(page, BUYER);
  await page.goto("/catalog");
  await page.getByRole("link", { name: "Lampu Belajar LED" }).first().click();
  await page.getByRole("button", { name: "Tambah ke keranjang" }).click();
  await expect(page.getByRole("status")).toContainText("Ditambahkan");
  await page.goto("/cart");
  await page.getByRole("link", { name: "Lanjut ke checkout" }).click();
  await expect(page.getByLabel(/Gerbang Utama/)).toBeVisible();
  await expect(page.getByText("Total bayar")).toBeVisible();
  await noA11yViolations(page);
  await page.getByRole("button", { name: "Buat pesanan" }).click();
  await expect(page.getByRole("heading", { name: "Pesanan dibuat" })).toBeVisible();
  await page.goto("/orders");
  await expect(page.locator(".badge", { hasText: "Menunggu" }).first()).toBeVisible();
});

test("penjual dan admin melihat dashboard sesuai peran", async ({ browser }) => {
  const s = await (await browser.newContext()).newPage();
  await login(s, SELLER);
  await expect(s.getByRole("heading", { name: "Dashboard penjual" })).toBeVisible();
  await noA11yViolations(s);
  const a = await (await browser.newContext()).newPage();
  await login(a, ADMIN);
  await expect(a.getByRole("heading", { name: "Dashboard admin" })).toBeVisible();
  await noA11yViolations(a);
});
