import type { Language } from "../language/language";
import { discount } from "./order";

export const productsTitle: Record<Language, string> = { en: "Products", es: "Productos" };

export const orderTexts: Record<Language, { discount: string; total: string; invalid: string }> = {
  en: {
    discount: `Order ${discount.from} or more of the same product and get ${discount.percent}% off that product.`,
    total: "Total",
    invalid: "Enter whole numbers, 0 or more.",
  },
  es: {
    // \u00a0 keeps the number and its percent sign on one line.
    discount: `Si pides ${discount.from} o más unidades del mismo producto, tienes un ${discount.percent}\u00a0% de descuento en ese producto.`,
    total: "Total",
    invalid: "Escribe números enteros, 0 o más.",
  },
};
