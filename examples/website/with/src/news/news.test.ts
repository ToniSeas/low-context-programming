import { readdirSync, readFileSync, rmSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, inject, test } from 'vitest';
import { useBrowser } from '../testing/browser';
import { buildCopy } from '../testing/build';

const open = useBrowser();
const newestFirst = ['April post', 'March post', 'February post', 'January post', 'Old year post'];
const see = 'see src/news';

async function links(address: string) {
  const { page } = await open(address);
  return page.locator('main a[href^="/news/"]:not([href="/news/"])').allInnerTexts();
}

describe('news', () => {
  test('the home page links to the three latest posts, the newest first', async () => {
    expect(await links('/'), see).toEqual(newestFirst.slice(0, 3));
  });

  test('/news/ lists all published posts, the newest first', async () => {
    expect(await links('/news/'), see).toEqual(newestFirst);
  });

  test('/news/ shows the date of each post', async () => {
    const { page } = await open('/news/');
    const dates = await page.locator('main time').allInnerTexts();
    expect(dates, see).toEqual(['20 April 2026', '10 March 2026', '1 February 2026', '5 January 2026', '31 December 2025']);
  });

  test('a post has its page under the name of its file, with its Markdown rendered', async () => {
    const { page, status } = await open('/news/Spring_Menu%202/');
    expect(status, see).toBe(200);
    expect(await page.locator('h1').innerText(), see).toBe('March post');
    expect(await page.locator('main time').innerText(), see).toBe('10 March 2026');
    expect(await page.locator('main strong').innerText(), see).toBe('bold');
  });

  test('the link to a post leads to its page', async () => {
    const { page } = await open('/news/');
    await page.getByRole('link', { name: 'March post' }).click();
    await page.waitForURL('**/news/Spring*/');
    expect(await page.locator('h1').innerText(), see).toBe('March post');
  });

  test('a draft has no page', async () => {
    expect((await open('/news/secret/')).status, see).toBe(404);
  });

  test('nothing of a draft is in any file of the site', () => {
    const dist = join(inject('folder'), 'dist');
    const leaks = readdirSync(dist, { recursive: true, encoding: 'utf8' })
      .filter((file) => statSync(join(dist, file)).isFile())
      .filter((file) => /Secret draft|Unfinished-secret-text|Borrador secreto|Texto-secreto-sin-terminar/.test(readFileSync(join(dist, file), 'utf8')));
    expect(leaks, see).toEqual([]);
  });

  // Each of these would otherwise publish a post that was meant to stay a draft, or show a wrong date.
  test.each([
    ['a misspelt draft mark', 'date: 2026-06-01\nDraft: true'],
    ['a draft mark that is not true or false', 'date: 2026-06-01\ndraft: yes'],
    ['a date that is not written year-month-day', 'date: 06/01/2026'],
  ])('%s stops the build', (_, lines) => {
    const { folder, ok, log } = buildCopy({ 'wrong.md': `---\ntitle: Wrong\n${lines}\n---\n` });
    rmSync(folder, { recursive: true, force: true });
    expect(ok, `the build should fail, ${see}/collection.ts`).toBe(false);
    expect(log, 'the error should name the post').toContain('wrong');
  });
});

const spanishTitles = ["Noticia de abril", "Noticia de marzo", "February post", "January post", "Old year post"];
const note = /todavía no está traducida/;

describe("news in Spanish", () => {
  test.each([["/es/", 3], ["/es/news/", 5]])("%s lists the posts, translated where there is a translation", async (address, count) => {
    const { page } = await open(address);
    const items = page.locator("main li").filter({ has: page.locator("a") });
    expect(await items.locator("a").allInnerTexts(), see).toEqual(spanishTitles.slice(0, count));
    const noted = await items.filter({ hasText: note }).locator("a").allInnerTexts();
    expect(noted, `only untranslated posts have the note, ${see}`).toEqual(spanishTitles.slice(2, count));
  });

  test("/es/news/ shows the dates in Spanish", async () => {
    const { page } = await open("/es/news/");
    expect(await page.locator("main time").allInnerTexts(), see).toEqual(
      ["20 de abril de 2026", "10 de marzo de 2026", "1 de febrero de 2026", "5 de enero de 2026", "31 de diciembre de 2025"]);
  });

  test("the link to a post in the Spanish list leads to its Spanish page", async () => {
    const { page } = await open("/es/news/");
    await page.getByRole("link", { name: "Noticia de marzo" }).click();
    await page.waitForURL("**/es/news/Spring*/");
    expect(await page.locator("h1").innerText(), see).toBe("Noticia de marzo");
    expect(await page.locator("main strong").innerText(), see).toBe("negrita");
    expect(await page.locator("main").innerText(), see).not.toMatch(note);
  });

  test("an untranslated post is in English, marked as such, with a note in Spanish", async () => {
    const { page, status } = await open("/es/news/february/");
    expect(status, see).toBe(200);
    expect(await page.locator("h1[lang=en]").innerText(), see).toBe("February post");
    expect(await page.locator("main [lang=en]").last().innerText(), see).toBe("Text of February.");
    expect(await page.locator("main").innerText(), see).toMatch(note);
    expect(await page.locator("main time").innerText(), see).toBe("1 de febrero de 2026");
  });

  test("an English post has no note and no translated text", async () => {
    const { page } = await open("/news/april/");
    const text = await page.locator("main").innerText();
    expect(text, see).toContain("Text of April.");
    expect(text, see).not.toMatch(note);
  });

  test("a draft with a translation has no Spanish page", async () => {
    expect((await open("/es/news/secret/")).status, see).toBe(404);
  });

  test.each([
    ["a translation of no post", "es/aprill.md", "title: Mal"],
    ["a draft mark in a translation", "es/february.md", "title: Mal\ndraft: true"],
    ["a date in a translation", "es/february.md", "title: Mal\ndate: 2026-06-01"],
  ])("%s stops the build", (_, file, lines) => {
    const { folder, ok, log } = buildCopy({ [file]: `---\n${lines}\n---\n` });
    rmSync(folder, { recursive: true, force: true });
    expect(ok, `the build should fail, ${see}`).toBe(false);
    expect(log, "the error should name the file").toContain(file.slice(3, -3));
  });
});
