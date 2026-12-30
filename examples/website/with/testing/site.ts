// Builds a copy of the project and lets a test visit it in a real browser.
import { execFile } from "node:child_process";
import { cp, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import { preview } from "astro";
import { chromium, type Page } from "playwright";

/** Post files by path inside the posts folder, each with its whole text. */
export type Posts = Record<string, string>;

const project = fileURLToPath(new URL("..", import.meta.url));
const require = createRequire(import.meta.url);
const astro = join(dirname(require.resolve("astro/package.json")), "bin/astro.mjs");

export function post(title: string, date: string, extra = "", text = "Text.") {
  return `---\ntitle: ${title}\ndate: ${date}\n${extra}---\n\n${text}\n`;
}

/** Builds the project, with `posts` and their `spanish` translations in place of its own if `posts` is given. Returns the folder of the copy; rejects with the build output. */
export async function buildSite(posts?: Posts, spanish: Posts = {}) {
  const root = await mkdtemp(join(tmpdir(), "site-"));
  for (const part of ["src", "public", "astro.config.mjs", "package.json", "tsconfig.json"]) {
    await cp(join(project, part), join(root, part), { recursive: true }).catch((error) => {
      if (error.code !== "ENOENT") throw error;
    });
  }
  if (posts) {
    await replacePosts(join(root, "src/news/posts"), posts);
    await replacePosts(join(root, "src/news/posts-es"), spanish);
  }
  await promisify(execFile)(process.execPath, [astro, "build"], {
    cwd: root,
    env: { ...process.env, NODE_ENV: "production" },
  }).catch((error) => {
    throw new Error(`astro build failed:\n${error.stdout}\n${error.stderr}`);
  });
  return root;
}

async function replacePosts(folder: string, posts: Posts) {
  await rm(folder, { recursive: true, force: true });
  await mkdir(folder, { recursive: true });
  for (const [path, text] of Object.entries(posts)) {
    await mkdir(dirname(join(folder, path)), { recursive: true });
    await writeFile(join(folder, path), text);
  }
}

/** A built and served site. Call `close` when done. */
export async function openSite(posts?: Posts, spanish?: Posts) {
  const root = await buildSite(posts, spanish);
  const server = await preview({
    root,
    logLevel: "error",
    server: { host: "127.0.0.1", port: 4400 + Math.floor(Math.random() * 1000) },
  });
  const browser = await chromium.launch();
  const page = await browser.newPage({ baseURL: `http://127.0.0.1:${server.port}` });

  return {
    async visit(address: string): Promise<Page> {
      await page.goto(address);
      return page;
    },
    /** The text of every file of the finished site. */
    async allFiles() {
      const entries = await readdir(join(root, "dist"), { recursive: true, withFileTypes: true });
      const files = entries.filter((entry) => entry.isFile());
      return Promise.all(files.map((file) => readFile(join(file.parentPath, file.name), "utf8")));
    },
    async close() {
      await browser.close();
      await server.stop();
      await rm(root, { recursive: true, force: true });
    },
  };
}
export type Site = Awaited<ReturnType<typeof openSite>>;
