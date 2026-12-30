import { afterAll, beforeAll, expect, test } from "vitest";
import { openSite, type Site } from "../../testing/site";

let site: Site;
beforeAll(async () => void (site = await openSite()));
afterAll(() => site?.close());

test("the home page shows the opening hours of each day", async () => {
  const page = await site.visit("/");
  const rows = await page.locator("#opening-hours tr").allInnerTexts();
  expect(rows.map((row) => row.replace(/\s+/g, " ")), "see src/opening-hours").toEqual([
    "Monday Closed",
    "Tuesday 7:00 – 18:00",
    "Wednesday 7:00 – 18:00",
    "Thursday 7:00 – 18:00",
    "Friday 7:00 – 18:00",
    "Saturday 7:00 – 18:00",
    "Sunday 8:00 – 13:00",
  ]);
});

test("the Spanish home page shows the opening hours of each day in Spanish", async () => {
  const page = await site.visit("/es/");
  const rows = await page.locator("#opening-hours tr").allInnerTexts();
  expect(rows.map((row) => row.replace(/\s+/g, " ")), "see src/opening-hours").toEqual([
    "Lunes Cerrado",
    "Martes 7:00 – 18:00",
    "Miércoles 7:00 – 18:00",
    "Jueves 7:00 – 18:00",
    "Viernes 7:00 – 18:00",
    "Sábado 7:00 – 18:00",
    "Domingo 8:00 – 13:00",
  ]);
});
