/** Fungsi murni untuk middleware: penjagaan awal dan Content-Security-Policy. */
export const PROTECTED_PREFIXES = ["/seller", "/admin", "/cart", "/checkout", "/orders", "/settings", "/account"];

export function isProtectedPath(pathname: string): boolean {
  return PROTECTED_PREFIXES.some((p) => pathname === p || pathname.startsWith(p + "/"));
}

/** Cookie sesi dari API Go (belio_session). Hanya cek keberadaan; keabsahan dicek API Go lewat /auth/me. */
export function hasSessionCookie(names: string[]): boolean {
  return names.includes("belio_session");
}

export function loginRedirectPath(pathname: string, search = ""): string {
  return `/login?next=${encodeURIComponent(pathname + search)}`;
}

export function buildCsp(nonce: string, dev = false): string {
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${dev ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data: blob:",
    "font-src 'self'",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}
