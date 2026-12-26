/** Before all tests: builds the site once and serves it. Tests read its address with `inject('url')`. */
import { rmSync } from 'node:fs';
import { preview } from 'astro';
import type { TestProject } from 'vitest/node';
import { buildCopy } from './build';

declare module 'vitest' {
  interface ProvidedContext {
    url: string;
    folder: string;
  }
}

export default async function serve(project: TestProject) {
  const { folder, ok, log } = buildCopy();
  if (!ok) throw new Error(`The site with the test posts doesn't build:\n${log}`);
  const server = await preview({ root: folder, logLevel: 'error', server: { host: '127.0.0.1', port: 4329 } });
  project.provide('url', `http://127.0.0.1:${server.port}`);
  project.provide('folder', folder);
  return async () => {
    await server.stop();
    rmSync(folder, { recursive: true, force: true });
  };
}
