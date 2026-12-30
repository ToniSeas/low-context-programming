// The languages of the site. An English page has its own address; the Spanish one has the same after /es.
// Also used in the browser, so nothing here may depend on Astro.

export type Language = "en" | "es";

/** What a link to a language is called: its own name for itself. */
export const languageNames: Record<Language, string> = { en: "English", es: "Español" };

const spanish = /^\/es(?=\/|$)/;

export function languageAt(address: string): Language {
  return spanish.test(address) ? "es" : "en";
}

/** The address of the same page in `language`, from its address in either language. */
export function addressIn(language: Language, address: string) {
  const english = address.replace(spanish, "") || "/";
  return language === "es" ? `/es${english}` : english;
}

export function otherThan(language: Language): Language {
  return language === "en" ? "es" : "en";
}

/** For `getStaticPaths` of a page in `src/pages/[...lang]/`: one path for each language. */
export const languagePaths: { language: Language; lang: string | undefined }[] = [
  { language: "en", lang: undefined },
  { language: "es", lang: "es" },
];
