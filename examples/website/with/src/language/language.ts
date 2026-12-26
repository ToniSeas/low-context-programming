/**
 * The languages of the site and their addresses. English addresses are as they
 * are, and the same page in Spanish has them after /es.
 * A text in both languages is a `Record<Language, ...>`, so none can be missing.
 */
export type Language = "en" | "es";

/** For dates and prices. */
export const locales: Record<Language, string> = { en: "en-GB", es: "es-ES" };

const spanish = /^\/es(?=\/|$)/;

export const languageOf = (url: URL): Language => (spanish.test(url.pathname) ? "es" : "en");

/** The address of a page in a language, from its English one, such as "/news/". */
export const addressIn = (language: Language, address: string) =>
  language === "es" ? "/es" + address : address;

/** The English address of the page at `url`, ending in "/". */
export const englishAddress = (url: URL) => url.pathname.replace(spanish, "").replace(/\/?$/, "/");

/** For getStaticPaths of a page in src/pages/[...lang]: once for each language. */
export const languagePaths = () => [{ params: { lang: undefined } }, { params: { lang: "es" } }];
