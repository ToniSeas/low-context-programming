import { defineCollection } from "astro:content";
import { glob } from "astro/loaders";
import { z } from "astro/zod";

const markdownIn = (base: string) =>
  glob({
    pattern: "*.md",
    base,
    // The address of a post is the name of its file, unchanged.
    generateId: ({ entry }) => entry.replace(/\.md$/, ""),
  });

// Strict, so a misspelt "draft" stops the build instead of publishing the post.
const news = defineCollection({
  loader: markdownIn("./src/content/news"),
  schema: z.strictObject({
    title: z.string(),
    date: z.coerce.date(),
    draft: z.boolean().default(false),
  }),
});

// The Spanish text of a post. Date and draft are set by the English file alone.
const newsEs = defineCollection({
  loader: markdownIn("./src/content/news-es"),
  schema: z.strictObject({ title: z.string() }),
});

export const collections = { news, newsEs };
