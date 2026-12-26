import { expect, test } from 'vitest';
import { useBrowser } from '../testing/browser';

const open = useBrowser();

test.each([
  ['Tuesday to Saturday', '7:00 to 18:00'],
  ['Sunday', '8:00 to 13:00'],
  ['Monday', 'Closed'],
])('the home page shows the opening hours of %s', async (days, hours) => {
  const { page } = await open('/');
  const row = page.locator('main tr').filter({ has: page.getByRole('rowheader', { name: days, exact: true }) });
  expect(await row.locator('td').allInnerTexts(), 'see src/opening-hours').toEqual([hours]);
});

// The times are written once for each language.
test("both languages show the same times", async () => {
  const times = async (address: string) => {
    const cells = await (await open(address)).page.locator("main tr td").allInnerTexts();
    return cells.map((text) => text.match(/\d+:\d+/g) ?? []);
  };
  expect(await times("/es/"), "the two lists in src/opening-hours differ").toEqual(await times("/"));
});

test.each([
  ["De martes a sábado", "de 7:00 a 18:00"],
  ["Domingo", "de 8:00 a 13:00"],
  ["Lunes", "Cerrado"],
])("the Spanish home page shows the opening hours of %s", async (days, hours) => {
  const { page } = await open("/es/");
  expect(await page.getByRole("heading", { name: "Horario" }).count(), "see src/opening-hours").toBe(1);
  const row = page.locator("main tr").filter({ has: page.getByRole("rowheader", { name: days, exact: true }) });
  expect(await row.locator("td").allInnerTexts(), "see src/opening-hours").toEqual([hours]);
});
