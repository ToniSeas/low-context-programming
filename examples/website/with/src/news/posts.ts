import { getCollection, type CollectionEntry } from "astro:content";
import { addressIn, type Language } from "../language/language";

/** A post as one language of the site shows it. */
export interface Post {
  id: string;
  title: string;
  date: Date;
  /** Of the title and text: "en" on the Spanish site if the post isn't translated. */
  language: Language;
  /** The file whose text is shown. */
  source: CollectionEntry<"posts"> | CollectionEntry<"spanishPosts">;
}

async function spanishTranslations() {
  const names = new Set((await getCollection("posts")).map((post) => post.id));
  const translations = await getCollection("spanishPosts");
  // A misnamed translation would otherwise leave its post in English without a word.
  for (const { id } of translations) {
    if (!names.has(id)) {
      throw new Error(`src/news/posts/es/${id}.md translates no post: there is no src/news/posts/${id}.md`);
    }
  }
  return new Map(translations.map((translation) => [translation.id, translation]));
}

/** Every post that is on the site, so without drafts, the newest first. */
export async function publishedPosts(language: Language): Promise<Post[]> {
  const translations = await spanishTranslations();
  const posts = await getCollection("posts", (post) => !post.data.draft);
  return posts
    .sort((a, b) => b.data.date.valueOf() - a.data.date.valueOf())
    .map((post) => {
      const translation = language === "es" ? translations.get(post.id) : undefined;
      const source = translation ?? post;
      const shown: Language = translation ? "es" : "en";
      return { id: post.id, title: source.data.title, date: post.data.date, language: shown, source };
    });
}

export const postAddress = (language: Language, post: Post) =>
  addressIn(language, "/news/" + encodeURIComponent(post.id) + "/");

/** For getStaticPaths of the page of a post, in both languages. */
export async function postPaths() {
  const paths = async (language: Language, lang?: "es") =>
    (await publishedPosts(language)).map((post) => ({ params: { lang, name: post.id }, props: { post } }));
  return [...(await paths("en")), ...(await paths("es", "es"))];
}
