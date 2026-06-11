import fsd from "@feature-sliced/steiger-plugin"
import { defineConfig } from "steiger"

export default defineConfig([
  ...fsd.configs.recommended,
  {
    ignores: ["./src/assets/**", "./src/main.tsx"],
  },
  {
    rules: {
      "fsd/insignificant-slice": "off",
    },
  },
  {
    files: ["./src/app/**"],
    rules: {
      "fsd/public-api": "error",
    },
  },
])
