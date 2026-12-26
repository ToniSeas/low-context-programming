import { defineCollection } from "astro:content";
import { glob } from "astro/loaders";
import { z } from "astro/zod";

export const posts = defineCollection({
  loader: glob({
    base: "./src/news/posts",
    pattern: "*.md",
    // Without this Astro would rewrite the name of the file, which is the address of the post.
    generateId: ({ entry }) => entry.replace(/\.md$/, ""),
  }),
  // Strict, so that a mistake in "draft" stops the build instead of publishing the post.
  schema: z.strictObject({
    title: z.string(),
    date: z.date(),
    draft: z.boolean().default(false),
  }),
});

/** The Spanish title and text of a post, in a file of the same name. The rest is the post's own. */
export const spanishPosts = defineCollection({
  loader: glob({
    base: "./src/news/posts/es",
    pattern: "*.md",
    generateId: ({ entry }) => entry.replace(/\.md$/, ""),
  }),
  // Strict, so that "draft" or "date" here stops the build instead of being ignored.
  schema: z.strictObject({ title: z.string() }),
});
