export const languages = ["en", "es"] as const;
export type Lang = (typeof languages)[number];

export const langOf = (path: string): Lang => (/^\/es(\/|$)/.test(path) ? "es" : "en");

/** The address of a page in one language. `path` is the English address, such as "/news/". */
export const localUrl = (path: string, lang: Lang) => (lang === "es" ? `/es${path}` : path);

/** The address of the same page in another language. */
export const switchUrl = (path: string, lang: Lang) => {
  const english = path.replace(/^\/es(?=\/|$)/, "") || "/";
  // The error page is a file, not a folder.
  return localUrl(english === "/404/" ? "/404.html" : english, lang);
};

/** For the pages under [...lang]: English has no prefix. */
export const langPaths = () => languages.map((lang) => ({ params: { lang: lang === "en" ? undefined : lang } }));

const en = {
  navLabel: "Main",
  home: "Home",
  news: "News",
  products: "Products",
  bakery: "Bakery",
  otherLanguage: "Español",
  homeHeading: "Bread, rolls and cake",
  welcome: "Welcome to Corn & Rye. Have a look at",
  whatWeBake: "what we bake",
  openingHours: "Opening hours",
  latestNews: "Latest news",
  allNews: "All news",
  homeDiscount: "If you order twelve or more of the same product, you get 15% off that product.",
  discount: "Enter how many you want of each product. If you order twelve or more of the same product, you get 15% off that product.",
  total: "Total",
  invalidQuantity: "Please enter whole numbers, 0 or more.",
  needsScript: "To work out the price of an order here, JavaScript has to be switched on.",
  // Shown only where a post has no text in the language of the page.
  inOtherLanguage: "",
  notTranslated: "",
  notFound: "Page not found",
  nothingHere: "There is nothing at this address.",
  goHome: "Go to the home page",
};

export const text: Record<Lang, typeof en> = {
  en,
  es: {
    navLabel: "Principal",
    home: "Inicio",
    news: "Noticias",
    products: "Productos",
    bakery: "Panadería",
    otherLanguage: "English",
    homeHeading: "Pan, panecillos y tartas",
    welcome: "Te damos la bienvenida a Corn & Rye. Echa un vistazo a",
    whatWeBake: "lo que horneamos",
    openingHours: "Horario",
    latestNews: "Últimas noticias",
    allNews: "Todas las noticias",
    homeDiscount: "Si pides doce o más de un mismo producto, tienes un 15\u00a0% de descuento en ese producto.",
    discount: "Indica cuántas unidades quieres de cada producto. Si pides doce o más de un mismo producto, tienes un 15\u00a0% de descuento en ese producto.",
    total: "Total",
    invalidQuantity: "Escribe números enteros, de 0 en adelante.",
    needsScript: "Para calcular aquí el precio de un pedido, hay que activar JavaScript.",
    inOtherLanguage: "en inglés",
    notTranslated: "Esta noticia todavía no está traducida al español. Se muestra en inglés.",
    notFound: "Página no encontrada",
    nothingHere: "No hay nada en esta dirección.",
    goHome: "Ir a la página de inicio",
  },
};
