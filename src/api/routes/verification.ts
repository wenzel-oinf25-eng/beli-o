import { z } from "zod";
import { defineRoute } from "../core";
import { SELLER, ADMIN, ok, created } from "./_shared";

/** Verifikasi penjual (Calvin). Nomor mengikuti docs/api-table.md. */
export const verificationRoutes = {
  /** 41 */ submitVerification: defineRoute({
    roles: [...SELLER], body: z.object({ evidenceUrl: z.string().trim().min(1) }),
    async run({ app, user, body }) { return created({ id: await app.concepts.sellerVerification.submit(user, body.evidenceUrl) }); },
  }),
  /** 42 */ myVerification: defineRoute({ roles: [...SELLER], async run({ app, user }) { return ok({ status: await app.concepts.sellerVerification.status(user) }); } }),
  /** 43 */ listVerifications: defineRoute({
    roles: [...ADMIN], query: z.object({ status: z.enum(["PENDING", "APPROVED", "REJECTED"]).optional() }),
    async run({ app, query }) { return ok(await app.concepts.sellerVerification.list(query.status)); },
  }),
  /** 44 */ approveVerification: defineRoute({ roles: [...ADMIN], async run({ app, session, params }) { await app.requests.approveVerification(session, params.id); return ok(); } }),
  /** 45 */ rejectVerification: defineRoute({
    roles: [...ADMIN], body: z.object({ reason: z.string().trim().min(1) }),
    async run({ app, session, params, body }) { await app.requests.rejectVerification(session, params.id, body.reason); return ok(); },
  }),
};
