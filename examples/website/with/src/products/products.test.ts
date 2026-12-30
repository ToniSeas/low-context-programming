import { afterAll, beforeAll, expect, test } from "vitest";
import { openSite, type Site } from "../../testing/site";

let site: Site;
beforeAll(async () => void (site = await openSite()));
afterAll(() => site?.close());

test("the products page shows each product with its price", async () => {
  const page = await site.visit("/products/");
  const names = await page.locator("main li h2").allInnerTexts();
  const prices = await page.locator("main li .price").allInnerTexts();
  expect(names.map((name, i) => `${name} ${prices[i]}`), "see src/products").toEqual([
    "Rye loaf €5.20",
    "Corn bread €3.50",
    "Roll €0.60",
    "Cheesecake €18.00",
  ]);
});

test("each product has a short description", async () => {
  const page = await site.visit("/products/");
  const descriptions = await page.locator("main li .description").allInnerTexts();
  expect(descriptions, "see src/products").toHaveLength(4);
  for (const description of descriptions) expect(description, "see src/products").toMatch(/\w+ \w+/);
});

test("the Spanish products page shows each product, description and price in Spanish", async () => {
  const page = await site.visit("/es/products/");
  const items = await page.locator("main li").allInnerTexts();
  // prices have a non-breaking space before the €
  const lines = items.map((item) => item.split(/\n+/).map((line) => line.replace(/\u00a0/g, " ")));
  expect(lines, "see src/products").toEqual([
    ["Pan de centeno", "Masa madre densa y oscura, con corteza firme.", "5,20 €"],
    ["Pan de maíz", "Dorado y tierno, un poco dulce.", "3,50 €"],
    ["Panecillo", "Crujiente por fuera y tierno por dentro, para el desayuno.", "0,60 €"],
    ["Tarta de queso", "Una tarta de queso entera al horno, rica y cremosa.", "18,00 €"],
  ]);
});
