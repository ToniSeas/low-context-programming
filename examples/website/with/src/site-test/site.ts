/**
 * For tests: builds a copy of the project with `astro build` and serves it.
 * `posts` (file name → file content) replaces the real news posts, and `spanish`
 * their Spanish translations.
 */
import { execFile } from 'node:child_process';
import { cp, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { promisify } from 'node:util';
import { preview } from 'astro';
import { chromium, type Page } from 'playwright';

const project = resolve(import.meta.dirname, '../..');
const run = promisify(execFile);

export type Posts = Record<string, string>;

export function post(title: string, date: string, more = '', text = `Text of ${title}.`): string {
  return `---\ntitle: "${title}"\ndate: ${date}\n${more}\n---\n\n${text}\n`;
}

export function translation(title: string, text = `Texto de ${title}.`): string {
  return `---\ntitle: "${title}"\n---\n\n${text}\n`;
}

async function replaceFolder(folder: string, files: Posts): Promise<void> {
  await rm(folder, { recursive: true, force: true });
  await mkdir(folder, { recursive: true });
  for (const [name, content] of Object.entries(files)) {
    await mkdir(dirname(join(folder, name)), { recursive: true });
    await writeFile(join(folder, name), content);
  }
}

async function copyProject(posts?: Posts, spanish: Posts = {}): Promise<string> {
  // The copy has to be somewhere from where Node finds the installed packages.
  const root = await mkdtemp(join(tmpdir(), 'corn-and-rye-'));
  for (const name of ['src', 'astro.config.mjs', 'tsconfig.json', 'package.json']) {
    await cp(join(project, name), join(root, name), { recursive: true });
  }
  if (posts) {
    await replaceFolder(join(root, 'src/news/posts'), posts);
    await replaceFolder(join(root, 'src/news/posts-es'), spanish);
  }
  return root;
}

/** Runs `astro build` in a built copy again, with whatever Astro cached there. */
export async function rebuild(root: string): Promise<void> {
  // Vitest's own NODE_ENV and MODE must not leak into the build.
  const env = { PATH: process.env.PATH, HOME: process.env.HOME, ASTRO_TELEMETRY_DISABLED: '1' };
  try {
    await run('astro', ['build'], { cwd: root, env: env as NodeJS.ProcessEnv });
  } catch (error) {
    const { stdout, stderr, message } = error as Error & { stdout?: string; stderr?: string };
    throw new Error(`astro build failed: ${message}\n${stdout}\n${stderr}`);
  }
}

/** Returns the folder of the built copy. Rejects with the output of `astro build` if it fails. */
export async function buildSite(posts?: Posts, spanish?: Posts): Promise<string> {
  const root = await copyProject(posts, spanish);
  await rebuild(root).catch(async (error) => {
    await rm(root, { recursive: true, force: true });
    throw error;
  });
  return root;
}

export interface Site {
  /** Opens an address like `/news/`. */
  visit(path: string): Promise<{ page: Page; status: number }>;
  /** The names and texts of all files in `dist`. */
  allFiles(): Promise<string>;
  close(): Promise<void>;
}

/** The names and texts of all files in a folder. */
export async function readAll(folder: string): Promise<string> {
  const entries = await readdir(folder, { recursive: true, withFileTypes: true });
  const texts = entries
    .filter((entry) => entry.isFile())
    .map(async (file) => `${file.name}\n${await readFile(join(file.parentPath, file.name), 'utf8')}`);
  return (await Promise.all(texts)).join('\n');
}

export async function openSite(posts?: Posts, spanish?: Posts): Promise<Site> {
  const root = await buildSite(posts, spanish);
  const server = await preview({ root, logLevel: 'silent', server: { host: '127.0.0.1' } });
  const browser = await chromium.launch();
  return {
    async visit(path) {
      const page = await browser.newPage();
      const response = await page.goto(`http://127.0.0.1:${server.port}${path}`);
      return { page, status: response!.status() };
    },
    allFiles: () => readAll(join(root, 'dist')),
    async close() {
      await browser.close();
      await server.stop();
      await rm(root, { recursive: true, force: true });
    },
  };
}
