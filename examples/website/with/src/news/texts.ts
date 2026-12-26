import type { Language } from "../language/language";

export const newsTexts: Record<Language, { title: string; latest: string }> = {
  en: { title: "News", latest: "Latest news" },
  es: { title: "Noticias", latest: "Últimas noticias" },
};
