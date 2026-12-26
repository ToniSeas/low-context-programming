export const languages = ['en', 'es'] as const;
export type Lang = (typeof languages)[number];

/** A text in every language of the site. */
export type Text = Record<Lang, string>;

/** The locale for dates. */
export const dateLocales: Text = { en: 'en-GB', es: 'es-ES' };
/** The locale for prices. English ones are written the Irish way, "€4.80". */
export const priceLocales: Text = { en: 'en-IE', es: 'es-ES' };

const en = {
  languageName: 'English',
  bakery: 'Bakery',
  mainNav: 'Main',
  home: 'Home',
  news: 'News',
  products: 'Products',
  welcome: 'Welcome to Corn & Rye',
  openingHours: 'Opening hours',
  latestNews: 'Latest news',
  notFound: 'Page not found',
  nothingHere: 'There is nothing at this address.',
  goHome: 'Go to the home page',
  discount: "Order twelve or more of the same product and get 15% off that product.",
  total: "Total",
  // Only shown where a post has no translation, which cannot happen in English.
  inEnglish: '',
  notTranslated: '',
};

const es: typeof en = {
  languageName: 'Español',
  bakery: 'Panadería',
  mainNav: 'Principal',
  home: 'Inicio',
  news: 'Noticias',
  products: 'Productos',
  welcome: 'Te damos la bienvenida a Corn & Rye',
  openingHours: 'Horario',
  latestNews: 'Últimas noticias',
  notFound: 'Página no encontrada',
  nothingHere: 'No hay nada en esta dirección.',
  goHome: 'Ir a la página de inicio',
  discount: "Si pides doce o más unidades de un mismo producto, tienes un 15\u00a0% de descuento en ese producto.",
  total: "Total",
  inEnglish: 'en inglés',
  notTranslated: 'Esta entrada todavía no está traducida, por eso se muestra en inglés.',
};

export const ui = { en, es };

/** The address of a page in a language, given its English address. */
export const localUrl = (lang: Lang, path: string) => (lang === 'en' ? path : `/${lang}${path}`);

/** The language of an address, and the English address of the same page. */
export function splitUrl(pathname: string): { lang: Lang; path: string } {
  const full = pathname.replace(/\/?$/, '/');
  return full.startsWith('/es/') ? { lang: 'es', path: full.slice(3) } : { lang: 'en', path: full };
}

/** For getStaticPaths of the pages under [...lang]: English has no prefix. */
export const langPaths = () =>
  languages.map((lang) => ({ params: { lang: lang === 'en' ? undefined : lang }, props: { lang } }));
