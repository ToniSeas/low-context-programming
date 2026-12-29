import { locales, type Language } from '../languages/languages';

/** An amount of euros as a language writes it, rounded to the cent. */
export function formatPrice(euros: number, language: Language): string {
  return new Intl.NumberFormat(locales[language], { style: 'currency', currency: 'EUR' }).format(euros);
}
