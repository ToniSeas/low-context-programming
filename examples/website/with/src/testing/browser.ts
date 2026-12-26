/** `open(address)` in a test file gives that page of the built site in Chromium. */
import { chromium, type Browser } from 'playwright';
import { afterAll, beforeAll, inject } from 'vitest';

export function useBrowser() {
  let browser: Browser;
  beforeAll(async () => {
    browser = await chromium.launch();
  });
  afterAll(() => browser.close());

  return async function open(address: string) {
    const page = await browser.newPage({ baseURL: inject('url') });
    const response = await page.goto(address);
    return { page, status: response!.status() };
  };
}
