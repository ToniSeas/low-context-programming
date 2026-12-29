import { afterAll, beforeAll, describe, expect, test } from 'vitest';
import { openSite, post, type Site } from '../site-test/site';

let site: Site;
beforeAll(async () => {
  site = await openSite({ 'a-post.md': post('A post', '2026-01-01') });
});
afterAll(() => site?.close());

const pages = ['/', '/news/', '/news/a-post/', '/products/', '/404/'];
const spanishPages = pages.map((path) => `/es${path}`);

/** Header and footer without what differs from page to page. */
async function frame(path: string) {
  const { page } = await site.visit(path);
  const header = await page.locator('header').innerHTML();
  return {
    header: header.replace(/ aria-current="\w+"/g, '').replace(/(class="language" href=)"[^"]*"/, '$1""'),
    footer: await page.locator('footer').innerHTML(),
  };
}

async function languageLink(path: string) {
  const { page } = await site.visit(path);
  const link = page.locator('header a.language');
  return [await link.textContent(), await link.getAttribute('href'), await link.getAttribute('lang')];
}

async function marked(path: string) {
  const { page } = await site.visit(path);
  return page
    .locator('header nav [aria-current]')
    .evaluateAll((links) => links.map((link) => `${link.textContent} ${link.getAttribute('aria-current')}`));
}

describe('layout (src/layout)', () => {
  test('every page has the same header with the navigation and the same footer', async () => {
    const frames = await Promise.all(pages.map(frame));
    for (const other of frames) expect(other).toEqual(frames[0]);
    const { page } = await site.visit('/');
    const links = await page.locator('header nav a').evaluateAll((all) => all.map((a) => a.getAttribute('href')));
    expect(links).toEqual(['/', '/news/', '/products/']);
  });

  test('every Spanish page has the same header and footer, in Spanish', async () => {
    const frames = await Promise.all(spanishPages.map(frame));
    for (const other of frames) expect(other).toEqual(frames[0]);
    const { page } = await site.visit('/es/');
    const links = await page
      .locator('header nav a')
      .evaluateAll((all) => all.map((a) => [a.textContent, a.getAttribute('href')]));
    expect(links).toEqual([
      ['Inicio', '/es/'],
      ['Noticias', '/es/news/'],
      ['Productos', '/es/products/'],
    ]);
    expect(await page.locator('header nav').getAttribute('aria-label')).toBe('Principal');
    expect(await page.locator('footer').textContent()).toBe('Corn & Rye · Panadería');
  });

  test('every page says which language it is in', async () => {
    for (const path of [...pages, ...spanishPages]) {
      const { page } = await site.visit(path);
      const language = path.startsWith('/es/') ? 'es' : 'en';
      expect(await page.locator('html').getAttribute('lang'), path).toBe(language);
    }
  });

  test('every page links to the same page in the other language', async () => {
    for (const path of pages) {
      expect(await languageLink(path), path).toEqual(['Español', `/es${path}`, 'es']);
      expect(await languageLink(`/es${path}`), `/es${path}`).toEqual(['English', path, 'en']);
      expect((await site.visit(`/es${path}`)).status, `/es${path}`).toBe(200);
    }
  });

  test('the navigation marks the current page of the Spanish site', async () => {
    expect(await marked('/es/')).toEqual(['Inicio page']);
    expect(await marked('/es/products/')).toEqual(['Productos page']);
    expect(await marked('/es/news/a-post/')).toEqual(['Noticias true']);
  });

  test('the navigation marks the current page', async () => {
    expect(await marked('/')).toEqual(['Home page']);
    expect(await marked('/news/')).toEqual(['News page']);
    expect(await marked('/products/')).toEqual(['Products page']);
  });

  test('on a post the navigation marks News as the current section', async () => {
    expect(await marked('/news/a-post/')).toEqual(['News true']);
  });

  test('on an unknown address the navigation marks nothing', async () => {
    expect(await marked('/nothing-here/')).toEqual([]);
  });
});
