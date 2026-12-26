/**
 * Builds a copy of the project whose posts are the test posts, so that tests
 * don't depend on what the bakery has written.
 * `extraPosts` maps a file name to its content. The caller removes `folder`.
 */
import { spawnSync } from 'node:child_process';
import { cpSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';

const project = join(import.meta.dirname, '../..');
const astro = join(dirname(createRequire(import.meta.url).resolve('astro/package.json')), 'bin/astro.mjs');

export function buildCopy(extraPosts: Record<string, string> = {}) {
  const folder = mkdtempSync(join(tmpdir(), 'corn-and-rye-'));
  for (const name of ['src', 'astro.config.mjs', 'tsconfig.json', 'package.json']) {
    cpSync(join(project, name), join(folder, name), { recursive: true });
  }
  const posts = join(folder, 'src/news/posts');
  rmSync(posts, { recursive: true, force: true });
  cpSync(join(project, 'src/news/test-posts'), posts, { recursive: true });
  for (const [name, content] of Object.entries(extraPosts)) writeFileSync(join(posts, name), content);

  // A time zone behind UTC shows whether a post's date shifts by a day.
  const env: NodeJS.ProcessEnv = { ...process.env, TZ: 'America/Mexico_City', ASTRO_TELEMETRY_DISABLED: '1' };
  delete env.NODE_ENV;
  const result = spawnSync(process.execPath, [astro, 'build'], { cwd: folder, env, encoding: 'utf8' });
  return { folder, ok: result.status === 0, log: result.stdout + result.stderr };
}
