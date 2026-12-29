import { defineConfig } from 'vitest/config';

// Every test file builds the whole site, which takes a while.
export default defineConfig({ test: { testTimeout: 120_000, hookTimeout: 120_000 } });
