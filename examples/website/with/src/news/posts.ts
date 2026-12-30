import { getCollection, type CollectionEntry } from "astro:content";
import { addressIn, type Language } from "../languages/languages";

export interface Post {
  /** The last part of its address. */
  name: string;
  address: string;
  date: Date;
  title: string;
  /** The language of `title` and `text`: English where the post isn't translated. */
  textLanguage: Language;
  /** What Astro's `render` takes. */
  text: CollectionEntry<"posts" | "spanishPosts">;
}

/** All posts that are not drafts, as the site in `language` shows them, the newest first. */
export async function publishedPosts(language: Language): Promise<Post[]> {
  const posts = await getCollection("posts");
  const translations = await spanishByName(posts);
  return (
    posts
      .filter((post) => !post.data.draft)
      // posts of the same day: by name, so that every build and both languages have the same order
      .sort((a, b) => b.data.date.getTime() - a.data.date.getTime() || a.id.localeCompare(b.id))
      .map((post) => {
        const translation = language === "es" ? translations.get(post.id) : undefined;
        const text = translation ?? post;
        return {
          name: post.id,
          address: addressIn(language, encodeURI(`/news/${post.id}/`)),
          date: post.data.date,
          title: text.data.title,
          textLanguage: translation ? "es" : "en",
          text,
        };
      })
  );
}

/** The translations by the name of their post. A translation of no post stops the build. */
async function spanishByName(posts: CollectionEntry<"posts">[]) {
  const names = new Set(posts.map((post) => post.id));
  const translations = await getCollection("spanishPosts");
  for (const { id } of translations) {
    if (!names.has(id)) throw new Error(`Translation "posts-es/${id}.md": there is no post "posts/${id}.md".`);
  }
  return new Map(translations.map((translation) => [translation.id, translation]));
}
