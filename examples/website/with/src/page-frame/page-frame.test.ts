import { afterAll, beforeAll, expect, test } from "vitest";
import { openSite, post, type Site } from "../../testing/site";

let site: Site;
beforeAll(async () => {
  site = await openSite({ "one.md": post("One", "2026-01-01") });
});
afterAll(() => site?.close());

const where = "see src/page-frame";
const addresses = ["/", "/news/", "/news/one/", "/products/", "/nowhere/"];

test("every page has the same header with the navigation and the same footer", async () => {
  const frames = [];
  for (const address of addresses) {
    const page = await site.visit(address);
    const links = await page
      .locator("header nav a")
      .evaluateAll((all) => all.map((a) => `${a.textContent} ${a.getAttribute("href")}`));
    const header = await page.locator("body > header").innerText();
    const footer = await page.locator("body > footer").innerText();
    frames.push({ links, header, footer });
  }
  expect(frames[0]?.links, where).toEqual(["Home /", "News /news/", "Products /products/"]);
  expect(frames[0]?.footer, where).toContain("Corn & Rye");
  for (const frame of frames) expect(frame, where).toEqual(frames[0]);
});

test.each([
  ["/", ["Home page"]],
  ["/news/", ["News page"]],
  ["/news/one/", ["News true"]],
  ["/products/", ["Products page"]],
  ["/nowhere/", []],
])("the navigation of %s marks %j", async (address, marked) => {
  const page = await site.visit(address);
  const found = await page
    .locator("nav a[aria-current]")
    .evaluateAll((all) => all.map((a) => `${a.textContent} ${a.getAttribute("aria-current")}`));
  expect(found, where).toEqual(marked);
});

test("every Spanish page has the header, navigation and footer in Spanish", async () => {
  for (const address of addresses) {
    const page = await site.visit("/es" + address);
    const nav = page.locator("header nav");
    // the page for an unknown address turns Spanish only once it is loaded
    await expect.poll(() => nav.getAttribute("aria-label"), { message: where }).toBe("Principal");
    const links = await nav.locator("a").evaluateAll((all) => all.map((a) => `${a.textContent} ${a.getAttribute("href")}`));
    expect(links, where).toEqual(["Inicio /es/", "Noticias /es/news/", "Productos /es/products/"]);
    expect(await page.locator("body > footer").innerText(), where).toBe("Corn & Rye · Panadería");
  }
});

test.each([
  ["/es/", ["Inicio page"]],
  ["/es/news/", ["Noticias page"]],
  ["/es/news/one/", ["Noticias true"]],
  ["/es/products/", ["Productos page"]],
  ["/es/nowhere/", []],
])("the navigation of %s marks %j", async (address, marked) => {
  const page = await site.visit(address);
  const found = await page
    .locator("nav a[aria-current]")
    .evaluateAll((all) => all.map((a) => `${a.textContent} ${a.getAttribute("aria-current")}`));
  expect(found, where).toEqual(marked);
});

test.each(addresses)("%s and its Spanish page link to each other", async (address) => {
  for (const [from, to, own, other, name] of [
    [address, "/es" + address, "en", "es", "Español"],
    ["/es" + address, address, "es", "en", "English"],
  ] as const) {
    const page = await site.visit(from);
    await expect.poll(() => page.locator("html").getAttribute("lang"), { message: where }).toBe(own);
    const link = page.locator("header a[hreflang]");
    await expect.poll(() => link.getAttribute("href"), { message: where }).toBe(to);
    expect(await link.getAttribute("hreflang"), where).toBe(other);
    expect(await link.innerText(), where).toBe(name);
  }
});

test.each([
  ["/", "Home", ["Bread and cake from Corn & Rye", "Opening hours", "Latest news"]],
  ["/es/", "Inicio", ["Pan y tartas de Corn & Rye", "Horario", "Últimas noticias"]],
  ["/es/news/", "Noticias", ["Noticias"]],
  ["/es/products/", "Productos", ["Productos", "Pan de centeno", "Pan de maíz", "Panecillo", "Tarta de queso"]],
])("%s has its title and headings in its language", async (address, title, headings) => {
  const page = await site.visit(address);
  expect(await page.title(), where).toBe(`${title} · Corn & Rye`);
  expect(await page.locator("main :is(h1, h2)").allInnerTexts(), where).toEqual(headings);
});
