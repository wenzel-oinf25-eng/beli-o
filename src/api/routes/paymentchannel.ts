import { z } from "zod";
import { defineRoute } from "../core";
import { BUYER, SELLER, ok } from "./_shared";

/** Kanal pembayaran penjual dan pilihan pembayaran saat checkout. */
export const paymentChannelRoutes = {
  /** 67 */ myPaymentChannels: defineRoute({ roles: [...SELLER], async run({ app, user }) { return ok(await app.concepts.paymentChannel.listBySeller(user)); } }),
  /** 68 */ savePaymentChannels: defineRoute({
    roles: [...SELLER],
    body: z.object({ channels: z.array(z.object({ method: z.string(), provider: z.string(), accountName: z.string().optional(), accountNo: z.string().optional() })).max(30) }),
    async run({ app, user, body }) { await app.concepts.paymentChannel.replace(user, body.channels); return ok(await app.concepts.paymentChannel.listBySeller(user)); },
  }),
  /** 69 */ paymentOptions: defineRoute({ roles: [...BUYER], async run({ app, session }) { return ok(await app.requests.paymentOptions(session)); } }),
  /** 70 */ sellerPaymentChannels: defineRoute({
    roles: [...BUYER],
    async run({ app, params }) { return ok((await app.concepts.paymentChannel.listBySeller(params.id)).map(({ method, provider, accountName, accountNo }) => ({ method, provider, accountName, accountNo }))); },
  }),
};
