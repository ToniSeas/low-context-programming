import { execSync } from 'node:child_process';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { beforeAll, describe, expect, it } from 'vitest';

const read = (file) => readFileSync(`dist/${file}`, 'utf8');
const postLinks = (html) => [...html.matchAll(/href="\/news\/([^"/]+)\/"/g)].map((m) => m[1]);

const newestFirst = [
  'sunday-mornings',
  'cheesecake-for-your-table',
  'rye-takes-time',
  'autumn-corn-bread',
];

beforeAll(() => {
  // Vitest sets NODE_ENV to "test", which would not give the real build.
  execSync('astro build', {
    env: { ...process.env, NODE_ENV: 'production', ASTRO_TELEMETRY_DISABLED: '1' },
  });
}, 60_000);

describe('built site', () => {
  it('lists published posts, the newest first', () => {
    expect(postLinks(read('news/index.html'))).toEqual(newestFirst);
    expect(postLinks(read('index.html'))).toEqual(newestFirst.slice(0, 3));
  });

  it('has a page for each published post and none for the draft', () => {
    for (const id of newestFirst) expect(existsSync(`dist/news/${id}/index.html`)).toBe(true);
    expect(existsSync('dist/news/spring-plans')).toBe(false);
    for (const file of readdirSync('dist', { recursive: true })) {
      if (file.endsWith('.html')) expect(read(file)).not.toContain('plans for spring');
    }
  });

  it('shows the opening hours', () => {
    const home = read('index.html');
    for (const text of ['Tuesday to Saturday', '7:00 to 18:00', '8:00 to 13:00', 'Closed']) {
      expect(home).toContain(text);
    }
  });

  it('mentions the discount on the home and products pages, in both languages', () => {
    for (const page of ['index.html', 'products/index.html']) {
      expect(read(page)).toContain('twelve or more of the same product and get 15% off');
      expect(read(`es/${page}`)).toContain('doce o más unidades de un mismo producto, tienes un 15\u00a0% de descuento');
    }
  });

  it('shows the prices', () => {
    const page = read('products/index.html');
    for (const price of ['€5.20', '€3.50', '€0.60', '€18.00']) expect(page).toContain(price);
  });

  it.each([
    ['index.html', '/', 'page'],
    ['news/index.html', '/news/', 'page'],
    ['news/rye-takes-time/index.html', '/news/', 'true'],
    ['products/index.html', '/products/', 'page'],
  ])('marks the current page in %s', (file, href, value) => {
    const marked = [...read(file).matchAll(/<a href="([^"]+)" aria-current="([^"]+)"/g)];
    expect(marked.map((m) => [m[1], m[2]])).toEqual([[href, value]]);
  });

  it('has a "not found" page that links home', () => {
    expect(read('404.html')).toMatch(/<a href="\/">Go to the home page<\/a>/);
    expect(read('es/404/index.html')).toMatch(/<a href="\/es\/">Ir a la página de inicio<\/a>/);
  });
});

describe('Spanish site', () => {
  const pages = () =>
    readdirSync('dist', { recursive: true })
      .map((file) => file.replaceAll('\\', '/'))
      .filter((file) => file.endsWith('.html'));
  const address = (file) => `/${file.replace(/index\.html$/, '')}`;
  const isNotFound = (file) => file === '404.html' || file === 'es/404/index.html';

  it('has the same pages as the English site', () => {
    const rest = pages().filter((file) => !isNotFound(file));
    const english = rest.filter((file) => !file.startsWith('es/'));
    const spanish = rest.filter((file) => file.startsWith('es/'));
    expect(spanish.sort()).toEqual(english.map((file) => `es/${file}`).sort());
  });

  it('links every page to the same page in the other language', () => {
    for (const file of pages()) {
      const spanish = file.startsWith('es/');
      let target = spanish ? address(file).slice(3) : `/es${address(file)}`;
      if (isNotFound(file)) target = spanish ? '/404.html' : '/es/404/';
      expect(read(file), file).toContain(`<a href="${target}" hreflang="${spanish ? 'en' : 'es'}"`);
      expect(read(file), file).toContain(`<html lang="${spanish ? 'es' : 'en'}">`);
    }
  });

  it('writes prices, dates and hours in Spanish', () => {
    const products = read('es/products/index.html');
    // Spanish puts a non-breaking space before the euro sign.
    for (const price of ['5,20', '3,50', '0,60', '18,00']) expect(products).toContain(`${price}\u00a0€`);
    expect(read('es/news/index.html')).toContain('17 de noviembre de 2026');
    expect(read('es/index.html')).toContain('De martes a sábado');
  });

  it('shows two posts translated, and two in English with a note', () => {
    const note = 'todavía no está traducida';
    for (const id of ['cheesecake-for-your-table', 'autumn-corn-bread']) {
      expect(read(`es/news/${id}/index.html`)).not.toContain(note);
      expect(read(`es/news/${id}/index.html`)).not.toContain('<h1 lang="en"');
    }
    for (const id of ['sunday-mornings', 'rye-takes-time']) {
      expect(read(`es/news/${id}/index.html`)).toContain(note);
      expect(read(`es/news/${id}/index.html`)).toContain('<h1 lang="en"');
    }
  });
});
