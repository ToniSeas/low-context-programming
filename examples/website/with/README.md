# Corn & Rye

The website of the bakery Corn & Rye: opening hours, news and products, in
English and in Spanish. It is built with Astro into plain files.

## Commands

- `npm test`: checks the types and runs every test
- `npm run dev`: shows the site while you edit it
- `npm run build`: writes the finished site to `dist/`
- `npm run preview`: serves `dist/`

The web server must answer unknown addresses with `dist/404.html`.

## Modules

- `src/pages/`: which address shows what (Astro requires this folder)
- `src/page-frame/`: header, navigation, footer and styles of every page
- `src/languages/`: which languages there are and the address of a page in each
- `src/opening-hours/`: the opening hours
- `src/news/`: the posts, their lists and their pages ([more](src/news/README.md))
- `src/products/`: the products and their prices
- `src/order/`: what an order of the products costs, with the discount
- `src/money/`: how an amount in euros is written in each language
- `src/not-found/`: what an unknown address shows
- `testing/`: builds a copy of the site for the tests

Also in `src/`: `content.config.ts`, where Astro expects the collections.

## To change

- Write, translate or publish a news post: [src/news/README.md](src/news/README.md)
- A price or a product: `src/products/products.ts`
- The discount: `src/order/total.ts`; its sentence, on the home and products
  pages: `src/order/DiscountNote.astro`
- The opening hours: `src/opening-hours/OpeningHours.astro`
- The navigation or footer: `src/page-frame/Frame.astro`
- Colours and layout: `src/page-frame/styles.css`
- A new page: a file in `src/pages/[...lang]/`, which makes it in both
  languages, and a link in `Frame.astro`

Each module keeps its own texts in both languages, next to each other.
Left out of the order: without JavaScript there is no total, and amounts too
large to add up exactly are not refused.

Tests of prices, hours and texts state the expected values, so change them too.
