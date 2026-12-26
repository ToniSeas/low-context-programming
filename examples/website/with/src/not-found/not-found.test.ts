import { expect, test } from 'vitest';
import { useBrowser } from '../testing/browser';

const open = useBrowser();

test.each(['/nowhere/', '/news/nowhere/'])('%s shows a page with a link to the home page', async (address) => {
  const { page, status } = await open(address);
  expect(status, 'see src/not-found').toBe(404);
  await page.locator('main').getByRole('link', { name: 'home page' }).click();
  await page.waitForURL((url) => url.pathname === '/');
});

test.each(["/es/nowhere/", "/es/news/nowhere/"])("%s shows a Spanish page with a link to the Spanish home page", async (address) => {
  const { page, status } = await open(address);
  expect(status, "see src/not-found").toBe(404);
  await page.getByRole("heading", { name: "Página no encontrada" }).waitFor({ timeout: 5000 });
  expect(await page.title(), "see src/not-found").toBe("Página no encontrada – Corn & Rye");
  await page.locator("main").getByRole("link", { name: "página de inicio" }).click();
  await page.waitForURL((url) => url.pathname === "/es/");
});

test.each([
  ["/news/nowhere/", "Español", "/es/news/nowhere/"],
  ["/es/news/nowhere/", "English", "/news/nowhere/"],
])("%s links to the same address in the other language", async (address, name, other) => {
  const { page } = await open(address);
  await page.locator(`header a[href="${other}"]`).waitFor({ timeout: 5000 });
  expect(await page.getByRole("link", { name, exact: true }).getAttribute("href"), "see src/not-found").toBe(other);
});
