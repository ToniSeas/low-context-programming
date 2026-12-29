/**
 * The languages of the site. English pages are at their address, Spanish pages at
 * the same address after `/es`. A page finds its language with `languageOf(Astro.url)`
 * and keeps its own texts.
 */
export type Language = 'en' | 'es';

/** For formatting dates and prices. */
export const locales: Record<Language, string> = { en: 'en-GB', es: 'es-ES' };

/** What each language calls itself. */
export const languageNames: Record<Language, string> = { en: 'English', es: 'Español' };

const spanishStart = /^\/es(?=\/|$)/;

export function languageOf(url: URL): Language {
  return spanishStart.test(url.pathname) ? 'es' : 'en';
}

export function otherLanguage(language: Language): Language {
  return language === 'en' ? 'es' : 'en';
}

/** The address in a language of the page that has `english` as its English address. */
export function addressIn(language: Language, english: string): string {
  return language === 'es' ? `/es${english}` : english;
}

export function englishAddress(address: string): string {
  return address.replace(spanishStart, '') || '/';
}
