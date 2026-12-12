import { describe, expect, it } from "vitest";
import { createChat } from "./index";

describe("Chat", () => {
  it("pembeli memulai, penjual membalas, unread dan markRead", async () => {
    const c = createChat();
    await expect(c.send({ buyer: "b", seller: "s", sender: "s", body: "halo" })).rejects.toMatchObject({ code: "FORBIDDEN" });
    await c.send({ buyer: "b", seller: "s", sender: "b", body: "  Masih ada?  " });
    await c.send({ buyer: "b", seller: "s", sender: "s", body: "Ada" });
    expect((await c.thread("b", "s")).map((m) => m.body)).toEqual(["Masih ada?", "Ada"]);
    expect(await c.unreadCount("s")).toBe(1);
    const [conv] = await c.conversations("s", "seller");
    expect(conv.unread).toBe(1);
    await c.markRead("b", "s", "s");
    expect(await c.unreadCount("s")).toBe(0);
    expect(await c.unreadCount("b")).toBe(1);
  });
  it("validasi", async () => {
    const c = createChat();
    await expect(c.send({ buyer: "b", seller: "b", sender: "b", body: "x" })).rejects.toMatchObject({ code: "INVALID" });
    await expect(c.send({ buyer: "b", seller: "s", sender: "z", body: "x" })).rejects.toMatchObject({ code: "FORBIDDEN" });
    await expect(c.send({ buyer: "b", seller: "s", sender: "b", body: "   " })).rejects.toMatchObject({ code: "INVALID" });
    await expect(c.send({ buyer: "b", seller: "s", sender: "b", body: "a".repeat(1001) })).rejects.toMatchObject({ code: "INVALID" });
  });
  it("hapus akun membersihkan pesan", async () => {
    const c = createChat();
    await c.send({ buyer: "b", seller: "s", sender: "b", body: "hi" });
    await c.removeByUser("b");
    expect(await c.thread("b", "s")).toEqual([]);
  });
});
