import type { NextConfig } from "next";

// Header keamanan dasar (C7). CSP ber-nonce dipasang di src/middleware.ts.
const securityHeaders = [
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
  { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains" },
];

/** Alamat API Go. Peramban hanya bicara ke origin Next.js; /api/v1/* diteruskan ke sini, jadi cookie sesi HttpOnly API Go berlaku di origin yang sama. */
const apiOrigin = (process.env.API_URL ?? "http://localhost:8080").replace(/\/+$/, "");

const nextConfig: NextConfig = {
  reactStrictMode: true,
  poweredByHeader: false,
  async rewrites() {
    return [{ source: "/api/v1/:path*", destination: `${apiOrigin}/api/v1/:path*` }];
  },
  images: {
    remotePatterns: [
      { protocol: "https", hostname: "*.public.blob.vercel-storage.com" },
      // Backend Go menyajikan gambar dari FrontendOrigin: isi UPLOAD_IMAGE_HOST (mis. beli-o.example.com).
      ...(process.env.UPLOAD_IMAGE_HOST ? [{ protocol: "https" as const, hostname: process.env.UPLOAD_IMAGE_HOST }] : []),
    ],
  },
  async headers() {
    return [{ source: "/:path*", headers: securityHeaders }];
  },
};
export default nextConfig;
