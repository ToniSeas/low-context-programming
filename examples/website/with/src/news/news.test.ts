import { rm, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { afterAll, beforeAll, describe, expect, test } from 'vitest';
import { buildSite, openSite, post, readAll, rebuild, translation, type Site } from '../site-test/site';

// The order of the file names differs from the order of the dates on purpose.
const posts = {
  'b-oldest.md': post('Oldest', '2026-01-05'),
  'a-middle.md': post('Middle', '2026-03-10'),
  'd-newest.md': post('Newest', '2026-06-20'),
  'Summer Fair_2.md': post('Summer fair', '2026-05-01'),
  'secret.md': post('Secret plan', '2026-07-01', 'draft: true', 'Hidden words. ![hidden](./hidden-picture.svg)'),
  'hidden-picture.svg': '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><title>Hidden drawing</title></svg>',
};

const spanish = {
  'd-newest.md': translation('Lo más nuevo'),
  'b-oldest.md': translation('Lo más antiguo'),
  'secret.md': translation('Plan reservado', 'Palabras ocultas. ![oculto](../posts/hidden-picture.svg)'),
};

let site: Site;
beforeAll(async () => {
  site = await openSite(posts, spanish);
});
afterAll(() => site?.close());

async function links(path: string) {
  const { page } = await site.visit(path);
  return page.locator('main li').evaluateAll((items) =>
    items.map((item) => [
      item.querySelector('a')?.textContent,
      item.querySelector('time')?.textContent,
      item.querySelector('a')?.getAttribute('href'),
    ]),
  );
}

describe('news (src/news)', () => {
  test('/news/ lists all posts with title and date, the newest first', async () => {
    expect(await links('/news/')).toEqual([
      ['Newest', '20 June 2026', '/news/d-newest/'],
      ['Summer fair', '1 May 2026', '/news/Summer%20Fair_2/'],
      ['Middle', '10 March 2026', '/news/a-middle/'],
      ['Oldest', '5 January 2026', '/news/b-oldest/'],
    ]);
  });

  test('the home page links to the three latest posts, the newest first', async () => {
    expect((await links('/')).map(([title]) => title)).toEqual(['Newest', 'Summer fair', 'Middle']);
  });

  test('a post has its own page under the name of its file, unchanged', async () => {
    const { page, status } = await site.visit('/news/Summer%20Fair_2/');
    expect(status).toBe(200);
    expect(await page.locator('h1').textContent()).toBe('Summer fair');
    expect(await page.locator('main time').textContent()).toBe('1 May 2026');
    expect(await page.locator('main').textContent()).toContain('Text of Summer fair.');
  });

  test('a draft, its text and its pictures are not on the site', async () => {
    expect((await site.visit('/news/secret/')).status).toBe(404);
    expect((await site.visit('/es/news/secret/')).status).toBe(404);
    const files = await site.allFiles();
    const secrets = ['Secret plan', 'Hidden words', 'Plan reservado', 'Palabras ocultas', 'Hidden drawing', 'hidden-picture'];
    for (const secret of secrets) expect(files).not.toContain(secret);
  });

  test('a published post that becomes a draft is gone after the next build', async () => {
    const picture = '![p](./hidden-picture.svg)';
    const root = await buildSite(
      { 'x.md': post('Withdrawn', '2026-01-01', '', picture), 'hidden-picture.svg': posts['hidden-picture.svg'] },
      { 'x.md': translation('Retirada', '![p](../posts/hidden-picture.svg)') },
    );
    try {
      await writeFile(join(root, 'src/news/posts/x.md'), post('Withdrawn', '2026-01-01', 'draft: true', picture));
      await rebuild(root);
      const files = await readAll(join(root, 'dist'));
      expect(files).not.toContain('Withdrawn');
      expect(files).not.toContain('Retirada');
      expect(files).not.toContain('Hidden drawing');
    } finally {
      await rm(root, { recursive: true, force: true });
    }
  });

  test('/es/news/ lists all posts, untranslated ones in English with a note', async () => {
    const { page } = await site.visit('/es/news/');
    const items = await page.locator('main li').evaluateAll((all) =>
      all.map((item) => [
        item.querySelector('a')?.textContent,
        item.querySelector('a')?.getAttribute('lang'),
        item.querySelector('time')?.textContent,
        item.querySelector('a')?.getAttribute('href'),
        item.querySelector('.note')?.textContent ?? null,
      ]),
    );
    const note = 'En inglés: todavía sin traducir.';
    expect(items).toEqual([
      ['Lo más nuevo', null, '20 de junio de 2026', '/es/news/d-newest/', null],
      ['Summer fair', 'en', '1 de mayo de 2026', '/es/news/Summer%20Fair_2/', note],
      ['Middle', 'en', '10 de marzo de 2026', '/es/news/a-middle/', note],
      ['Lo más antiguo', null, '5 de enero de 2026', '/es/news/b-oldest/', null],
    ]);
  });

  test('the Spanish home page links to the three latest posts', async () => {
    expect((await links('/es/')).map(([title]) => title)).toEqual(['Lo más nuevo', 'Summer fair', 'Middle']);
    const { page } = await site.visit('/es/');
    expect(await page.locator('main section:has(ul) h2').textContent()).toBe('Últimas noticias');
  });

  test('a translated post is shown in Spanish on the Spanish site', async () => {
    const { page } = await site.visit('/es/news/d-newest/');
    expect(await page.locator('h1').textContent()).toBe('Lo más nuevo');
    expect(await page.locator('main time').textContent()).toBe('20 de junio de 2026');
    expect(await page.locator('main').textContent()).toContain('Texto de Lo más nuevo.');
    expect(await page.locator('main').textContent()).not.toContain('Text of');
    expect(await page.locator('main .note').count()).toBe(0);
  });

  test('an untranslated post is shown in English with a note in Spanish', async () => {
    const { page } = await site.visit('/es/news/a-middle/');
    expect(await page.locator('main .note').textContent()).toBe(
      'Esta noticia todavía no está traducida al español. Se muestra en inglés.',
    );
    expect(await page.locator('h1[lang="en"]').textContent()).toBe('Middle');
    expect(await page.locator('main div[lang="en"]').textContent()).toContain('Text of Middle.');
  });

  test.each([
    ['a translation of no post', 'y.md', translation('Y'), /no post/],
    ['a date in a translation', 'x.md', post('X', '2026-01-01'), /date/],
    ['a translation ending in .markdown', 'x.markdown', translation('X'), /end in \.md/],
  ])('the build stops at %s', async (_, name, content, message) => {
    await expect(buildSite({ 'x.md': post('X', '2026-01-01') }, { [name]: content })).rejects.toThrow(message);
  });

  test.each([
    ['a misspelled draft mark', 'x.md', post('X', '2026-01-01', 'Draft: true'), /Draft/],
    ['a draft mark that is not true or false', 'x.md', post('X', '2026-01-01', 'draft: yes'), /draft/],
    ['an empty date', 'x.md', post('X', ''), /date/],
    ['a date that does not exist', 'x.md', post('X', '2026-02-30'), /2026-02-30/],
    ['a post ending in .markdown', 'x.markdown', post('X', '2026-01-01'), /end in \.md/],
    ['a post ending in .MD', 'x.MD', post('X', '2026-01-01'), /end in \.md/],
    ['a post in a subfolder', 'old/x.md', post('X', '2026-01-01'), /subfolder/],
    ['a file name that breaks addresses', 'why?.md', post('X', '2026-01-01'), /file name/],
  ])('the build stops at %s', async (_, name, content, message) => {
    await expect(buildSite({ [name]: content })).rejects.toThrow(message);
  });
});
