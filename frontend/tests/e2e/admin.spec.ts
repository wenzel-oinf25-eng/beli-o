import { expect, test } from "@playwright/test";
import { ADMIN, BUYER, login, mutating, SELLER, SELLER2, slow, noA11yViolations } from "./helpers";

// Data dari seed Go: penjual Sari dan Rudi belum terverifikasi. Spec ini mengajukan verifikasi Rudi,
// lalu admin menyetujuinya lewat UI. Langkah yang sudah pernah dijalankan pada basis data yang sama dilewati.

test("API admin menolak pembeli, penjual, dan pengunjung", async ({ browser, request }) => {
  expect((await request.get("/api/v1/admin/verifications")).status()).toBe(401);
  for (const email of [BUYER, SELLER]) {
    const p = await (await browser.newContext()).newPage();
    await login(p, email);
    expect((await p.request.get("/api/v1/admin/verifications")).status()).toBe(403);
    expect((await p.request.patch("/api/v1/admin/promotion-settings", { data: { totalSlots: 1, smallSellerSharePercent: 1 }, ...mutating })).status()).toBe(403);
    expect((await p.request.post("/api/v1/admin/communities", { data: { name: "x", location: "y", emailDomains: [] }, ...mutating })).status()).toBe(403);
  }
});

test("admin menyetujui verifikasi penjual lewat UI", async ({ browser }) => {
  test.setTimeout(120_000);
  const seller = await (await browser.newContext()).newPage();
  await login(seller, SELLER2);
  const sub = await seller.request.post("/api/v1/seller/verification", { data: { evidenceUrl: "https://contoh.test/kartu-rudi.jpg" }, ...mutating });
  test.skip(!sub.ok(), "Rudi sudah mengajukan/terverifikasi pada basis data ini");

  const a = await (await browser.newContext()).newPage();
  await login(a, ADMIN);
  await a.goto("/admin/verifications");
  await expect(a.getByRole("heading", { name: "Dashboard admin" })).toBeVisible(slow);
  const [res] = await Promise.all([
    a.waitForResponse((r) => /\/verifications\/[^/]+\/approve$/.test(r.url()), slow),
    a.getByRole("button", { name: /^Setujui/ }).first().click(),
  ]);
  expect(res.status()).toBe(204);
  await expect(a.getByRole("status")).toContainText("Penjual diverifikasi", slow);
  const me = await (await seller.request.get("/api/v1/seller/verification")).json();
  expect(JSON.stringify(me)).toContain("APPROVED");
});

test("admin menolak pengajuan wajib beralasan, dan menurunkan produk", async ({ browser }) => {
  test.setTimeout(120_000);
  const a = await (await browser.newContext()).newPage();
  await login(a, ADMIN);
  await a.goto("/admin");
  await expect(a.getByRole("tab", { name: "Moderasi produk" })).toBeVisible(slow);
  await noA11yViolations(a);

  const target = a.getByRole("article", { name: /Rak Buku Lipat/ });
  test.skip((await target.count()) === 0, "Rak Buku Lipat sudah diturunkan pada basis data ini");
  await target.getByRole("button", { name: /Turunkan/ }).click();
  const dlg = a.getByRole("dialog");
  await expect(dlg).toBeVisible();
  await dlg.getByRole("button", { name: "Turunkan", exact: true }).click(); // tanpa alasan: tidak ada permintaan, dialog tetap
  await expect(dlg).toBeVisible();
  await dlg.getByLabel("Alasan").fill("Melanggar aturan komunitas");
  const [res] = await Promise.all([
    a.waitForResponse((x) => x.url().includes("/takedown"), slow),
    dlg.getByRole("button", { name: "Turunkan", exact: true }).click(),
  ]);
  expect(res.status()).toBe(204);
  await a.goto("/catalog");
  await expect(a.getByRole("link", { name: "Rak Buku Lipat" })).toHaveCount(0);
});

test("admin membuat komunitas (nama ganda ditolak) dan mengatur slot promosi", async ({ browser }) => {
  test.setTimeout(120_000);
  const a = await (await browser.newContext()).newPage();
  await login(a, ADMIN);
  await a.goto("/admin");
  await a.getByRole("tab", { name: "Komunitas" }).click();
  const name = `Komunitas Uji ${Date.now()}`;
  const form = a.getByRole("region", { name: "Buat komunitas" });
  await form.getByLabel("Nama").fill(name);
  await form.getByLabel("Lokasi").fill("Surabaya");
  await form.getByRole("button", { name: "Buat" }).click();
  await expect(a.getByRole("status")).toContainText("Komunitas dibuat", slow);
  await form.getByLabel("Nama").fill(name);
  await form.getByLabel("Lokasi").fill("Surabaya");
  await form.getByRole("button", { name: "Buat" }).click();
  await expect(a.locator(".toast.bad")).toBeVisible(slow); // nama komunitas ganda ditolak API (409)

  await a.goto("/admin");
  await a.getByRole("tab", { name: "Slot promosi" }).click();
  await expect(a.getByRole("heading", { name: "Slot promosi" })).toBeVisible(slow);
  await a.getByLabel("Porsi penjual kecil (%)").fill("40");
  await a.getByRole("button", { name: "Simpan" }).click();
  await expect(a.getByRole("status")).toContainText("Pengaturan promosi disimpan", slow);
  // Di UI nilai di luar rentang dihentikan validasi bawaan peramban; server tetap menolaknya sendiri.
  await a.getByLabel("Porsi penjual kecil (%)").fill("150");
  expect(await a.getByLabel("Porsi penjual kecil (%)").evaluate((el: HTMLInputElement) => el.validity.rangeOverflow)).toBe(true);
  const bad = await a.request.patch("/api/v1/admin/promotion-settings", { data: { totalSlots: 10, smallSellerSharePercent: 150 }, ...mutating });
  expect(bad.status()).toBeGreaterThanOrEqual(400);
  expect(bad.status()).toBeLessThan(500);
  await a.getByLabel("Dari").fill("2030-01-02");
  await a.getByLabel("Sampai").fill("2030-01-01");
  await expect(a.getByText("Tanggal mulai harus sebelum tanggal akhir.")).toBeVisible();
});
