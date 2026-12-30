import { afterAll, beforeAll, expect, test } from "vitest";
import { openSite, type Site } from "../../testing/site";

let site: Site;
beforeAll(async () => void (site = await openSite()));
afterAll(() => site?.close());

test.each(["/nowhere/", "/news/no-such-post/", "/deep/er/address"])(
  "%s shows a page with a link to the home page",
  async (address) => {
    const page = await site.visit(address);
    expect(await page.locator("h1").innerText(), "see src/not-found").toBe("Page not found");
    expect(await page.locator("main a").getAttribute("href"), "see src/not-found").toBe("/");
  },
);

test.each(["/es/nowhere/", "/es/news/no-such-post/", "/es/deep/er/address"])(
  "%s shows a page in Spanish with a link to the Spanish home page",
  async (address) => {
    const page = await site.visit(address);
    const where = "see src/not-found";
    await expect.poll(() => page.locator("h1").innerText(), { message: where }).toBe("Página no encontrada");
    expect(await page.title(), where).toBe("Página no encontrada · Corn & Rye");
    expect(await page.locator("main").innerText(), where).toContain("No hay nada en esta dirección.");
    expect(await page.locator("main a").getAttribute("href"), where).toBe("/es/");
  },
);
