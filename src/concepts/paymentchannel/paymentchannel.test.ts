import { describe, expect, it } from "vitest";
import { createPaymentChannel } from "./index";

describe("PaymentChannel", () => {
  it("tanpa kanal menerima semua; dengan kanal hanya yang terdaftar", async () => {
    const c = createPaymentChannel();
    expect(await c.supports("s", "QRIS_SIM", "DANA")).toBe(true);
    await c.replace("s", [{ method: "TRANSFER_SIM", provider: "BCA", accountName: "Sari", accountNo: "123" }]);
    expect(await c.supports("s", "TRANSFER_SIM", "BCA")).toBe(true);
    expect(await c.supports("s", "TRANSFER_SIM", "BRI")).toBe(false);
    expect(await c.supports("s", "QRIS_SIM", "DANA")).toBe(false);
  });
  it("validasi dan hapus", async () => {
    const c = createPaymentChannel();
    await expect(c.replace("s", [{ method: "QRIS_SIM", provider: "BRI" }])).rejects.toMatchObject({ code: "INVALID" });
    await expect(c.replace("s", [{ method: "QRIS_SIM", provider: "DANA" }, { method: "QRIS_SIM", provider: "DANA" }])).rejects.toMatchObject({ code: "INVALID" });
    await c.replace("s", [{ method: "QRIS_SIM", provider: "DANA" }]);
    await c.removeBySeller("s");
    expect(await c.listBySeller("s")).toEqual([]);
  });
});
