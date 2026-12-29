import { afterAll, beforeAll, describe, expect, test } from 'vitest';
import { openSite, type Site } from '../site-test/site';

let site: Site;
beforeAll(async () => {
  site = await openSite();
});
afterAll(() => site?.close());

describe('opening hours (src/opening-hours)', () => {
  test('the home page shows the opening hours', async () => {
    const { page } = await site.visit('/');
    const rows = await page.locator('main dl > div').allInnerTexts();
    expect(rows.map((row) => row.replace(/\s+/g, ' '))).toEqual([
      'Monday Closed',
      'Tuesday to Saturday 7:00 to 18:00',
      'Sunday 8:00 to 13:00',
    ]);
  });

  test('the Spanish home page shows the opening hours in Spanish', async () => {
    const { page } = await site.visit('/es/');
    expect(await page.locator('main section:has(dl) h2').textContent()).toBe('Horario');
    const rows = await page.locator('main dl > div').allInnerTexts();
    expect(rows.map((row) => row.replace(/\s+/g, ' '))).toEqual([
      'Lunes Cerrado',
      'De martes a sábado De 7:00 a 18:00',
      'Domingo De 8:00 a 13:00',
    ]);
  });
});
