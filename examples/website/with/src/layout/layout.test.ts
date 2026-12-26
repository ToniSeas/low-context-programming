import { readdirSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, inject, test } from "vitest";
import { useBrowser } from '../testing/browser';

const open = useBrowser();
const see = 'see src/layout';
const addresses = ['/', '/news/', '/news/april/', '/products/', '/nowhere/'];

describe('layout', () => {
  test.each(addresses)('%s has the header with the navigation and the footer', async (address) => {
    const { page } = await open(address);
    for (const [name, href] of [['Home', '/'], ['News', '/news/'], ['Products', '/products/']]) {
      const link = page.locator('header nav').getByRole('link', { name, exact: true });
      expect(await link.getAttribute('href'), see).toBe(href);
    }
    const footer = async (at: string) => (await open(at)).page.locator('body > footer').innerText();
    expect(await footer(address), see).toBe(await footer('/'));
  });

  test.each([
    ['/', ['Home']],
    ['/news/', ['News']],
    ['/news/april/', ['News']],
    ['/products/', ['Products']],
    ['/nowhere/', []],
  ])('on %s the navigation marks %j', async (address, marked) => {
    const { page } = await open(address);
    expect(await page.locator('header nav [aria-current]').allInnerTexts(), see).toEqual(marked);
  });
});

describe("layout in two languages", () => {
  const dist = () => join(inject("folder"), "dist");
  const english = () => readdirSync(dist(), { recursive: true, encoding: "utf8" })
    .map((file) => "/" + file.replaceAll("\\", "/"))
    .filter((file) => file.endsWith("/index.html") && !file.startsWith("/es/"))
    .map((file) => encodeURI(file.slice(0, -"index.html".length)));

  test("every page links to the same page in the other language", async () => {
    expect(english().length, see).toBeGreaterThan(5);
    for (const address of english()) {
      for (const [from, to, name] of [[address, "/es" + address, "Español"], ["/es" + address, address, "English"]]) {
        const { page, status } = await open(from!);
        expect(status, `${from}, ${see}`).toBe(200);
        const href = await page.locator("header").getByRole("link", { name, exact: true }).getAttribute("href");
        expect(href, `on ${from}, ${see}`).toBe(to);
        await page.close();
      }
    }
  });

  test.each(["/es/", "/es/news/", "/es/news/april/", "/es/products/", "/es/nowhere/"])(
    "%s is marked as Spanish and has the Spanish header and footer", async (address) => {
      const { page } = await open(address);
      await page.locator("html[lang=es]").waitFor({ timeout: 5000 });
      const nav = page.getByRole("navigation", { name: "Principal" });
      for (const [name, href] of [["Inicio", "/es/"], ["Noticias", "/es/news/"], ["Productos", "/es/products/"]]) {
        expect(await nav.getByRole("link", { name, exact: true }).getAttribute("href"), see).toBe(href);
      }
      expect(await page.locator("body > footer").innerText(), see).toBe("Corn & Rye, panadería");
    });

  test.each([
    ["/es/", ["Inicio"]],
    ["/es/news/", ["Noticias"]],
    ["/es/news/april/", ["Noticias"]],
    ["/es/products/", ["Productos"]],
  ])("on %s the navigation marks %j", async (address, marked) => {
    const { page } = await open(address);
    expect(await page.locator("header nav [aria-current]").allInnerTexts(), see).toEqual(marked);
  });

  test.each([
    ["/", "Welcome to Corn & Rye", "Latest news"],
    ["/es/", "Te damos la bienvenida a Corn & Rye", "Últimas noticias"],
  ])("%s has its headings in its language", async (address, welcome, news) => {
    const { page } = await open(address);
    expect(await page.locator("h1").innerText(), see).toBe(welcome);
    expect(await page.getByRole("heading", { name: news }).count(), see).toBe(1);
  });

  test.each([["/es/", "Inicio"], ["/es/news/", "Noticias"], ["/es/products/", "Productos"]])(
    "the tab of %s is titled %s", async (address, title) => {
      const { page } = await open(address);
      expect(await page.title(), see).toBe(`${title} – Corn & Rye`);
    });
});
