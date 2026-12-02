import { defineConfig } from "vitest/config";
import path from "node:path";

export default defineConfig({
  resolve: { alias: { "@": path.resolve(__dirname, "src") } },
  test: {
    include: ["src/**/*.test.ts", "tests/unit/**/*.test.ts"], testTimeout: 20000,
    coverage: {
      provider: "v8",
      include: ["src/concepts/**", "src/syncs/**", "src/lib/**", "src/api/**"],
      exclude: ["**/index.ts", "src/lib/db.ts", "src/lib/mailer.ts", "src/api/runtime.ts", "**/*.test.ts", "**/scenarios.ts", "src/persistence/**", "src/generated/**",
        // Kode yang hanya jalan di browser atau butuh cookie Next.js: diuji lewat Playwright (tests/e2e), bukan tes unit.
        "src/lib/client-api.ts", "src/lib/i18n.tsx", "src/lib/i18n-server.ts", "src/lib/notif-store.ts", "src/lib/viewer.ts"],
      // M3 >= 60%, M6 >= 80%. Naikkan ambang sesuai milestone.
      thresholds: { lines: 60, functions: 60, statements: 60, branches: 50 },
    },
  },
});
