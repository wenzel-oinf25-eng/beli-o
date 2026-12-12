import type { ReactNode } from "react";

/** Template dibuat ulang di setiap pindah halaman, jadi animasi masuk berjalan lagi tiap navigasi. */
export default function Template({ children }: { children: ReactNode }) {
  return <div className="page-in">{children}</div>;
}
