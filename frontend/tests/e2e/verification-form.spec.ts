import { expect, test } from "@playwright/test";
import { ADMIN, login, noA11yViolations, SELLER, slow } from "./helpers";

// PNG 1x1 valid; dikirim multipart ke API Go, disimpan di PostgreSQL (BYTEA), bukan di layanan publik.
const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==", "base64");

test("penjual mengajukan verifikasi dengan NIK dan foto KTP; hanya admin melihatnya", async ({ browser }) => {
  test.setTimeout(120_000);
  const s = await (await browser.newContext()).newPage();
  await login(s, SELLER);
  await s.goto("/seller");
  const status = await (await s.request.get("/api/v1/seller/verification")).json();
  test.skip(status.data?.status !== "UNVERIFIED" && status.data?.status !== "REJECTED", "Sari sudah mengajukan pada basis data ini");

  await s.getByRole("button", { name: /Ajukan verifikasi/ }).click();
  const form = s.getByRole("form", { name: "Formulir pengajuan verifikasi" });
  await form.getByLabel("Nama toko").fill("Toko Sari E2E");
  await form.getByLabel("Nomor WhatsApp").fill("081234567890");
  await form.getByLabel("Nama sesuai KTP").fill("Sari Dewi");
  await form.getByLabel("NIK").fill("3578123456789012");
  await form.getByLabel("Foto KTP").setInputFiles({ name: "ktp.png", mimeType: "image/png", buffer: PNG });
  await form.getByLabel("Mengapa toko Anda perlu diverifikasi?").fill("Saya menjual buku kuliah bekas di kampus sejak 2025.");
  await form.getByLabel(/Saya menyatakan/).check();
  const [res] = await Promise.all([
    s.waitForResponse((r) => r.url().endsWith("/seller/verification") && r.request().method() === "POST", slow),
    form.getByRole("button", { name: "Kirim pengajuan" }).click(),
  ]);
  expect(res.status()).toBe(201);
  // Penjual tidak pernah menerima NIK kembali.
  expect(JSON.stringify(await (await s.request.get("/api/v1/seller/verification")).json())).not.toContain("3578123456789012");

  const a = await (await browser.newContext()).newPage();
  await login(a, ADMIN);
  await a.goto("/admin");
  await a.getByRole("tab", { name: /Verifikasi penjual/ }).click();
  const card = a.getByRole("listitem").filter({ hasText: "Toko Sari E2E" });
  await expect(card).toContainText("3578123456789012", slow);
  const img = card.getByRole("img", { name: "Foto KTP" });
  await expect(img).toBeVisible(slow);
  await expect.poll(() => img.evaluate((e: HTMLImageElement) => e.naturalWidth), slow).toBeGreaterThan(0);
  await noA11yViolations(a);

  // Pengunjung dan penjual lain tidak boleh mengambil foto KTP.
  const src = await img.getAttribute("src");
  const guest = await (await browser.newContext()).request.get(src!);
  expect(guest.status()).toBe(401);
});
