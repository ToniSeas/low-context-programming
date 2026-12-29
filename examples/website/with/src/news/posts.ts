/** How other parts of the site read posts. Drafts are never among them (see collection.ts). */
import { getCollection, type CollectionEntry } from 'astro:content';
import { addressIn, type Language } from '../languages/languages';
import { checkDate, checkFileEndings } from './mistakes';

/** A post as one language of the site shows it. */
export interface Post {
  address: string;
  title: string;
  date: Date;
  /** The language of title and text: English on the Spanish site if there is no translation. */
  language: Language;
  /** What to render as the text. */
  content: CollectionEntry<'news'> | CollectionEntry<'newsInSpanish'>;
}

/** All published posts, the newest first; posts of the same day by file name. */
export async function publishedPosts(language: Language): Promise<Post[]> {
  checkFileEndings();
  const posts = await getCollection('news');
  await Promise.all(posts.map((post) => checkDate(post.id)));
  posts.sort((a, b) => b.data.date.getTime() - a.data.date.getTime() || a.id.localeCompare(b.id));
  const translations = language === 'es' ? await getCollection('newsInSpanish') : [];
  return posts.map((post) => {
    const translation = translations.find(({ id }) => id === post.id);
    const content = translation ?? post;
    return {
      address: addressIn(language, `/news/${encodeURIComponent(post.id)}/`),
      title: content.data.title,
      date: post.data.date,
      language: translation ? language : 'en',
      content,
    };
  });
}

export async function postPaths(language: Language) {
  return (await publishedPosts(language)).map((post) => ({ params: { name: post.content.id }, props: { post } }));
}
