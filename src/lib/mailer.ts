/** Pengiriman email verifikasi. Tanpa layanan email, tautan dicetak ke log server (cukup untuk pengembangan dan demo). */
export async function sendVerificationEmail(email: string, token: string): Promise<void> {
  const base = process.env.APP_URL ?? "http://localhost:3000";
  const link = `${base}/api/auth/verify?token=${token}`;
  // TODO: ganti dengan layanan email bila diizinkan oleh mata kuliah (lihat starter repo).
  console.log(`[verifikasi] ${email}: ${link}`);
}
