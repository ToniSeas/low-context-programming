// What a post file and its translation must contain. A mistake stops the build.
import { defineCollection } from "astro:content";
import { glob } from "astro/loaders";
import { z } from "astro/zod";

export const posts = defineCollection({
  loader: filesIn("posts"),
  // Strict, so that a misspelled `draft` can't publish a draft.
  schema: z.strictObject({
    title: z.string().min(1),
    date: z.date(),
    draft: z.boolean().default(false),
  }),
});

export const spanishPosts = defineCollection({
  loader: filesIn("posts-es"),
  // The date and the draft mark are the post's own.
  schema: z.strictObject({ title: z.string().min(1) }),
});

function filesIn(folder: string) {
  // Folders are matched too, so that a file in one is reported instead of silently left out.
  return glob({
    base: `./src/news/${folder}`,
    pattern: "**/*.md",
    generateId: ({ entry }) => fileName(entry),
  });
}

/** The name in the post's address: the file's own, not the simplified one Astro would make. */
function fileName(path: string) {
  // "/" is a folder; the others have a special meaning in an address and would break links.
  if (/[/#?%]/.test(path)) {
    throw new Error(`Post "${path}": put it directly in its folder in src/news, without # ? % in its name.`);
  }
  return path.replace(/\.md$/, "");
}
