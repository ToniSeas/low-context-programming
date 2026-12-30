import { localUrl, type Lang } from "./i18n";

interface Post {
  id: string;
  data: { date: Date; draft: boolean };
}

/** The posts that belong on the site: no drafts, the newest first. */
export function published<T extends Post>(posts: T[]): T[] {
  return posts
    .filter((post) => !post.data.draft)
    .sort((a, b) => b.data.date.getTime() - a.data.date.getTime() || a.id.localeCompare(b.id));
}

export const postUrl = (post: { id: string }, lang: Lang = "en") =>
  localUrl(`/news/${encodeURIComponent(post.id)}/`, lang);

const locales = { en: "en-GB", es: "es-ES" };

// A date without a time is read as midnight UTC, so it is formatted in UTC too.
export const formatDate = (date: Date, lang: Lang = "en") =>
  new Intl.DateTimeFormat(locales[lang], { dateStyle: "long", timeZone: "UTC" }).format(date);

const euros = {
  en: new Intl.NumberFormat("en-IE", { style: "currency", currency: "EUR" }),
  es: new Intl.NumberFormat("es-ES", { style: "currency", currency: "EUR" }),
};

export const formatPrice = (price: number, lang: Lang) => euros[lang].format(price);
