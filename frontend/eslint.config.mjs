import { FlatCompat } from "@eslint/eslintrc";
import path from "node:path";
import { fileURLToPath } from "node:url";

const compat = new FlatCompat({ baseDirectory: path.dirname(fileURLToPath(import.meta.url)) });

// C2: frontend hanya presentasi. Tidak boleh ada akses basis data atau autentikasi sisi server selain lewat API Go.
const noServerData = {
  files: ["src/**/*.{ts,tsx}"],
  rules: {
    "no-restricted-imports": ["error", {
      patterns: [{ group: ["@prisma/client", "@prisma/*", "pg", "next-auth", "next-auth/*"], message: "Frontend tidak boleh mengakses basis data atau Auth.js. Gunakan API Go lewat /api/v1." }],
    }],
  },
};

const config = [
  { ignores: ["next-env.d.ts", ".next/**", "node_modules/**", "coverage/**", "playwright-report/**", "test-results/**"] },
  ...compat.extends("next/core-web-vitals", "next/typescript"),
  noServerData,
];

export default config;
