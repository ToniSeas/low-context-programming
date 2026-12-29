import { afterAll, beforeAll, describe, expect, test } from 'vitest';
import { openSite, type Site } from '../site-test/site';

let site: Site;
beforeAll(async () => {
  site = await openSite();
});
afterAll(() => site?.close());

describe('products (src/products)', () => {
  test('/products/ shows each product with a description and its price', async () => {
    const { page } = await site.visit('/products/');
    const products = await page.locator('main li').evaluateAll((items) =>
      items.map((item) => ({
        name: item.querySelector('h2')?.textContent,
        price: item.querySelector('.price')?.textContent,
        described: (item.querySelector('.description')?.textContent ?? '').length > 10,
      })),
    );
    expect(products).toEqual([
      { name: 'Rye loaf', price: '€5.20', described: true },
      { name: 'Corn bread', price: '€3.50', described: true },
      { name: 'Roll', price: '€0.60', described: true },
      { name: 'Cheesecake', price: '€18.00', described: true },
    ]);
  });

  test('/es/products/ shows each product in Spanish, with a Spanish price', async () => {
    const { page } = await site.visit('/es/products/');
    expect(await page.locator('h1').textContent()).toBe('Productos');
    const products = await page.locator('main li').evaluateAll((items) =>
      items.map((item) => [item.querySelector('h2')?.textContent, item.querySelector('.price')?.textContent]),
    );
    // A no-break space keeps the euro sign on the line of its number.
    expect(products).toEqual([
      ['Pan de centeno', '5,20\u00a0€'],
      ['Pan de maíz', '3,50\u00a0€'],
      ['Panecillo', '0,60\u00a0€'],
      ['Tarta de queso', '18,00\u00a0€'],
    ]);
    const descriptions = await page.locator('main .description').allTextContents();
    expect(descriptions.map((text) => text.split(' ')[0])).toEqual(['Una', 'Dorado', 'Un', 'Una']);
  });
});

/** Opens a products page and types the quantities. */
async function order(path: string, quantities: Record<string, string>) {
  const { page } = await site.visit(path);
  for (const [name, quantity] of Object.entries(quantities)) {
    await page.getByLabel(name, { exact: true }).pressSequentially(quantity);
  }
  return page;
}

async function total(quantities: Record<string, string>, path = '/products/') {
  return (await order(path, quantities)).getByRole('status').textContent();
}

describe('order total (src/products)', () => {
  test('each product has a quantity field labelled with its name, in both languages', async () => {
    for (const [path, names] of [
      ['/products/', ['Rye loaf', 'Corn bread', 'Roll', 'Cheesecake']],
      ['/es/products/', ['Pan de centeno', 'Pan de maíz', 'Panecillo', 'Tarta de queso']],
    ] as const) {
      const { page } = await site.visit(path);
      for (const name of names) {
        expect(await page.getByLabel(name, { exact: true }).getAttribute('type'), name).toBe('number');
      }
    }
  });

  test('before anything is entered the total is zero', async () => {
    expect(await total({})).toBe('Total: €0.00');
  });

  test('the total adds up what is entered, at once', async () => {
    expect(await total({ 'Rye loaf': '2', Roll: '3' })).toBe('Total: €12.20');
  });

  test('eleven of a product cost the full price', async () => {
    expect(await total({ Roll: '11' })).toBe('Total: €6.60');
  });

  test('twelve or more of a product get 15 % off', async () => {
    expect(await total({ Roll: '12' })).toBe('Total: €6.12');
    expect(await total({ Roll: '13' })).toBe('Total: €6.63');
  });

  test('half a cent left by the discount is rounded up', async () => {
    expect(await total({ 'Corn bread': '13' })).toBe('Total: €38.68');
  });

  test('the discount applies only to the product ordered twelve times', async () => {
    expect(await total({ Cheesecake: '12', 'Rye loaf': '1' })).toBe('Total: €188.80');
  });

  test('different products are not added together to reach the discount', async () => {
    expect(await total({ 'Rye loaf': '6', Roll: '6' })).toBe('Total: €34.80');
  });

  test('an emptied field counts as nothing', async () => {
    const page = await order('/products/', { 'Rye loaf': '2', Roll: '3' });
    await page.getByLabel('Roll', { exact: true }).fill('');
    expect(await page.getByRole('status').textContent()).toBe('Total: €10.40');
  });

  test('a negative number or a fraction gives a request for whole numbers instead of a total', async () => {
    for (const wrong of ['-1', '2.5', '1e']) {
      expect(await total({ 'Rye loaf': '2', Roll: wrong }), wrong).toBe('Enter whole numbers, 0 or more.');
    }
    expect(await total({ Panecillo: '-1' }, '/es/products/')).toBe('Escribe números enteros, 0 o más.');
  });

  test('the Spanish total is in Spanish, with a Spanish amount', async () => {
    expect(await total({ 'Tarta de queso': '12' }, '/es/products/')).toBe('Total: 183,60\u00a0€');
  });

  test('the home and products pages say in a sentence, in both languages, when there is a discount', async () => {
    const english = 'Order 12 or more of the same product and get 15 % off that product.';
    const spanish = 'Si pides 12 o más unidades del mismo producto, ese producto tiene un 15 % de descuento.';
    for (const [path, sentence] of [
      ['/', english],
      ['/products/', english],
      ['/es/', spanish],
      ['/es/products/', spanish],
    ]) {
      const { page } = await site.visit(path);
      expect(await page.getByText(sentence).count(), path).toBe(1);
    }
  });

  test('after going back to the page the total matches the quantities still entered', async () => {
    const page = await order('/products/', { Roll: '3' });
    await page.getByRole('link', { name: 'Home' }).click();
    await page.waitForURL(/\/$/);
    await page.goBack();
    expect(await page.getByLabel('Roll', { exact: true }).inputValue()).toBe('3');
    expect(await page.getByRole('status').textContent()).toBe('Total: €1.80');
  });
});
