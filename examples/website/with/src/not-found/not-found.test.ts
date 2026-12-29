import { afterAll, beforeAll, describe, expect, test } from 'vitest';
import { openSite, type Site } from '../site-test/site';

let site: Site;
beforeAll(async () => {
  site = await openSite();
});
afterAll(() => site?.close());

describe('not found page (src/not-found)', () => {
  test('an unknown address shows a page with a link to the home page', async () => {
    const { page, status } = await site.visit('/no/such/address/');
    expect(status).toBe(404);
    expect(await page.locator('h1').textContent()).toBe('Page not found');
    expect(await page.locator('main a').getAttribute('href')).toBe('/');
  });

  test('an unknown address below /es/ shows the page in Spanish', async () => {
    const { page } = await site.visit('/es/no/such/address/');
    await page.waitForURL('**/es/404/', { timeout: 5000 });
    expect(await page.title()).toBe('Página no encontrada · Corn & Rye');
    expect(await page.locator('h1').textContent()).toBe('Página no encontrada');
    expect(await page.locator('main p').textContent()).toBe('No hay nada en esta dirección. Ir a la página de inicio.');
    expect(await page.locator('main a').getAttribute('href')).toBe('/es/');
  });
});
