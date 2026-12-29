/**
 * The news posts and their Spanish translations as Astro content collections,
 * registered in src/content.config.ts. Drafts and their translations aren't in them.
 */
import { defineCollection } from 'astro:content';
import { glob, type Loader, type LoaderContext } from 'astro/loaders';
import { z } from 'astro/zod';

// The file name becomes the address unchanged, so it has to work as one.
function nameOfFile({ entry }: { entry: string }): string {
  const name = entry.replace(/\.md$/, '');
  if (name.includes('/')) throw new Error(`News post "${entry}" is in a subfolder. Put it directly in the folder.`);
  if (/[?#%]/.test(name)) throw new Error(`News post "${entry}": a file name can't contain ? # or %.`);
  return name;
}

function markdownIn(folder: string): Loader {
  return glob({ base: folder, pattern: '**/*.md', generateId: nameOfFile });
}

type Entry = Parameters<LoaderContext['store']['set']>[0];

// Drafts must not even be loaded: Astro copies the pictures of every loaded post into `dist`.
function onlyStoring(context: LoaderContext, wanted: (entry: Entry) => boolean): LoaderContext {
  return {
    ...context,
    store: {
      ...context.store,
      set(entry) {
        if (wanted(entry)) return context.store.set(entry);
        // It may still be stored from a time when it was wanted.
        context.store.delete(entry.id);
        return false;
      },
    },
  };
}

function withoutDrafts(loader: Loader): Loader {
  return { ...loader, load: (context) => loader.load(onlyStoring(context, (entry) => !entry.data.draft)) };
}

// The posts as written, which only Vite can give without Node's types.
const originals = import.meta.glob<string>('./posts/*.md', { query: '?raw', import: 'default' });

// Astro hands its loaders the readers it uses itself, but leaves them out of the public type.
type Readers = Map<string, { getEntryInfo(file: { contents: string; fileUrl: URL }): Promise<{ data: { draft?: unknown } }> }>;

/** Which posts exist, by name, and whether each is a draft. */
async function draftMarks(context: LoaderContext): Promise<Map<string, boolean>> {
  const { config, entryTypes } = context as LoaderContext & { entryTypes: Readers };
  const markdown = entryTypes.get('.md')!;
  const marks = Object.entries(originals).map(async ([path, read]) => {
    const fileUrl = new URL(path, new URL('news/', config.srcDir));
    const { data } = await markdown.getEntryInfo({ contents: await read(), fileUrl });
    const name = path.slice('./posts/'.length, -'.md'.length);
    return [name, data.draft === true] as const;
  });
  return new Map(await Promise.all(marks));
}

// A translation is published with its post.
function ofPublishedPosts(loader: Loader): Loader {
  return {
    ...loader,
    async load(context) {
      const drafts = await draftMarks(context);
      // Astro doesn't set an unchanged file again, so drop what may no longer stay first.
      for (const id of context.store.keys()) {
        if (drafts.get(id) !== false) context.store.delete(id);
      }
      await loader.load(
        onlyStoring(context, ({ id }) => {
          const draft = drafts.get(id);
          if (draft === undefined) throw new Error(`Translation "${id}.md": there is no post of this name.`);
          return !draft;
        }),
      );
    },
  };
}

const title = z.string().min(1);

export const news = defineCollection({
  loader: withoutDrafts(markdownIn('./src/news/posts')),
  // Strict, so that a misspelled `draft` stops the build instead of publishing the post.
  schema: z.strictObject({ title, date: z.date(), draft: z.boolean().default(false) }),
});

export const newsInSpanish = defineCollection({
  loader: ofPublishedPosts(markdownIn('./src/news/posts-es')),
  // The date and the draft mark are the post's own.
  schema: z.strictObject({ title }),
});
