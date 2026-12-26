import { locales, type Language } from "../language/language";

const spanishEuros = new Intl.NumberFormat(locales.es, { style: "currency", currency: "EUR" });

/** An amount in euros, as the pages of a language write it. */
export const priceText = (amount: number, language: Language) =>
  language === "es" ? spanishEuros.format(amount) : `€${amount.toFixed(2)}`;
