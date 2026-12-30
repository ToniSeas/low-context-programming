// Also used in the browser, so nothing here may depend on Astro.
import type { Language } from "../languages/languages";

const locales: Record<Language, string> = { en: "en-IE", es: "es-ES" };

/** An amount in euros as `language` writes it. */
export function formatEuros(euros: number, language: Language) {
  return new Intl.NumberFormat(locales[language], { style: "currency", currency: "EUR" }).format(euros);
}
