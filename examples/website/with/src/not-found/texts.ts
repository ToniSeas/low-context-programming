import type { Language } from "../language/language";

export const notFoundTexts: Record<Language, { title: string; before: string; link: string }> = {
  en: { title: "Page not found", before: "There is nothing at this address. Go to the", link: "home page" },
  es: { title: "Página no encontrada", before: "No hay nada en esta dirección. Ve a la", link: "página de inicio" },
};
