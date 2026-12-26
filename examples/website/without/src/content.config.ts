import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

const posts = (base: string) =>
  glob({
    base,
    pattern: '*.md',
    // The address of a post is the name of its file, exactly as written.
    generateId: ({ entry }) => entry.replace(/\.md$/, ''),
  });

const news = defineCollection({
  loader: posts('./src/content/news'),
  // Strict, so that a typo such as "drafts: true" stops the build instead of publishing the post.
  schema: z.strictObject({
    title: z.string(),
    date: z.coerce.date(),
    draft: z.boolean().default(false),
  }),
});

// Spanish translations, each under the same file name as its English post.
// The date, and whether it is a draft, come from the English post only.
const newsEs = defineCollection({
  loader: posts('./src/content/news-es'),
  schema: z.strictObject({ title: z.string() }),
});

export const collections = { news, newsEs };
