import { expect, test } from 'vitest';
import { useBrowser } from '../testing/browser';

const open = useBrowser();

test.each([
  ['Rye loaf', '€5.20'],
  ['Corn bread', '€3.50'],
  ['Roll', '€0.60'],
  ['Cheesecake', '€18.00'],
])('/products/ shows %s with a description and its price', async (name, price) => {
  const { page } = await open('/products/');
  const product = page.locator('main li').filter({ has: page.getByRole('heading', { name, exact: true }) });
  expect(await product.locator('.price').allInnerTexts(), 'see src/products').toEqual([price]);
  expect(await product.locator('.description').innerText(), 'see src/products').not.toBe('');
});

test.each([
  ["Pan de centeno", "5,20 €"],
  ["Pan de maíz", "3,50 €"],
  ["Panecillo", "0,60 €"],
  ["Tarta de queso", "18,00 €"],
])("/es/products/ shows %s with a description and its price", async (name, price) => {
  const { page } = await open("/es/products/");
  const product = page.locator("main li").filter({ has: page.getByRole("heading", { name, exact: true }) });
  const shown = await product.locator(".price").allInnerTexts();
  // The space before the euro sign is one that does not break the line.
  expect(shown.map((text) => text.replace(/\u00a0/g, " ")), "see src/products").toEqual([price]);
  expect(await product.locator(".description").innerText(), "see src/products").not.toBe("");
});
