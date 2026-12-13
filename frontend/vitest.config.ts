import { defineConfig } from "vitest/config";
import path from "node:path";

export default defineConfig({
  resolve: { alias: { "@": path.resolve(__dirname, "src") } },
  test: {
    include: ["src/**/*.test.ts", "tests/unit/**/*.test.ts"],
    testTimeout: 20000,
    coverage: {
      provider: "v8",
      reporter: ["text", "json-summary", "html"],
      include: ["src/lib/**"],
      // Kode yang hanya jalan di browser atau butuh cookie Next.js diuji lewat Playwright (tests/e2e), bukan tes unit.
      exclude: ["src/lib/en/index.ts", "src/lib/client-api.ts", "src/lib/i18n.tsx", "src/lib/i18n-server.ts", "src/lib/notif-store.ts", "src/lib/viewer.ts", "**/*.test.ts"],
    },
  },
});
