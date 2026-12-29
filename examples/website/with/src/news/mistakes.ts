/** Stops the build at mistakes in posts that Astro would pass over without a word. */

// Astro reads only files ending in `.md`; these would just be missing from the site.
const otherEndings = import.meta.glob('./{posts,posts-es}/**/*.{MD,Md,mD,markdown,Markdown,MARKDOWN,mdown,mkd,mkdn,mdwn}', {
  query: '?raw',
});
// The text as written, which only Vite can give without Node's types.
const sources = import.meta.glob<string>('./posts/*.md', { query: '?raw', import: 'default' });

export function checkFileEndings(): void {
  const [file] = Object.keys(otherEndings);
  if (file) throw new Error(`News post "${file}": the name of a post has to end in .md.`);
}

/** Astro reads 2026-02-30 as 2 March, so look at what was written. */
export async function checkDate(id: string): Promise<void> {
  const source = await sources[`./posts/${id}.md`]?.();
  const written = source?.match(/^date:\s*(\d{4})-(\d\d?)-(\d\d?)/m);
  if (!written) return;
  const [year, month, day] = written.slice(1).map(Number) as [number, number, number];
  const real = new Date(Date.UTC(year, month - 1, day));
  if (real.getUTCMonth() !== month - 1) {
    throw new Error(`News post "${id}.md": there is no day ${written[0].replace(/date:\s*/, '')}.`);
  }
}
