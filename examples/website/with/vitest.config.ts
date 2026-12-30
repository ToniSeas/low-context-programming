import { defineConfig } from "vitest/config";

export default defineConfig({
  // each test file builds a whole site
  test: { testTimeout: 30_000, hookTimeout: 120_000 },
});
