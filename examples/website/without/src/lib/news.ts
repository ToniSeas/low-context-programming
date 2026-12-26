import { getCollection, type CollectionEntry } from 'astro:content';
import { localUrl, type Lang } from '../i18n';

export interface Post {
  id: string;
  date: Date;
  title: string;
  /** The language of the title and the text: English where there is no translation. */
  lang: Lang;
  entry: CollectionEntry<'news'> | CollectionEntry<'newsEs'>;
}

/** All published posts, the newest first. Every page must get its posts from here. */
export async function getPosts(lang: Lang): Promise<Post[]> {
  const all = await getCollection('news');
  const translations = await getCollection('newsEs');

  // A misnamed translation would otherwise be ignored without a word.
  const orphan = translations.find(({ id }) => !all.some((post) => post.id === id));
  if (orphan) throw new Error(`src/content/news-es/${orphan.id}.md has no English post of that name`);

  return all
    .filter(({ data }) => !data.draft)
    .sort((a, b) => b.data.date.valueOf() - a.data.date.valueOf() || a.id.localeCompare(b.id))
    .map((original) => {
      const translation = lang === 'es' ? translations.find(({ id }) => id === original.id) : undefined;
      const entry = translation ?? original;
      return {
        id: original.id,
        date: original.data.date,
        title: entry.data.title,
        lang: translation ? lang : 'en',
        entry,
      };
    });
}

export const postUrl = (lang: Lang, id: string) => localUrl(lang, `/news/${encodeURIComponent(id)}/`);
