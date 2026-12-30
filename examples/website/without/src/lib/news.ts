import { getCollection } from "astro:content";
import type { Lang } from "./i18n";
import { published } from "./posts";

/**
 * Every page gets its posts from here, so a draft cannot slip through.
 * `title` and `body` are in `textLang`: English where there is no translation.
 */
export async function getPosts(lang: Lang) {
  const all = await getCollection("news");
  const translations = await getCollection("newsEs");

  // A misnamed translation would otherwise go unnoticed, with the post staying in English.
  const orphan = translations.find((translation) => !all.some((post) => post.id === translation.id));
  if (orphan) throw new Error(`src/content/news-es/${orphan.id}.md has no post of that name in src/content/news/`);

  return published(all).map((post) => {
    const translation = lang === "es" ? translations.find(({ id }) => id === post.id) : undefined;
    const textLang: Lang = translation ? "es" : "en";
    return {
      id: post.id,
      date: post.data.date,
      title: (translation ?? post).data.title,
      textLang,
      body: translation ?? post,
    };
  });
}

export type NewsPost = Awaited<ReturnType<typeof getPosts>>[number];
