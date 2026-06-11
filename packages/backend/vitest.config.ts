import { defineConfig } from "vitest/config"

export default defineConfig({
  test: {
    coverage: {
      exclude: [
        "convex/**/*.test.ts",
        "convex/_generated/**",
        "convex/schema.ts",
        "convex/auth.ts",
        "convex/http.ts",
        "vitest.config.ts",
      ],
      include: ["convex/**/*.ts"],
      provider: "v8",
      thresholds: {
        branches: 100,
        functions: 100,
        lines: 100,
        statements: 100,
      },
    },
    environment: "node",
  },
})
