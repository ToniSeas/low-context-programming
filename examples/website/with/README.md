# Corn & Rye

The website of the bakery, built with Astro 7: home page with opening hours and
latest news, news posts written in Markdown, and the products with their prices.
Every page is in English and, at the same address after `/es`, in Spanish.

## Commands

- `npm run dev` shows the site while you work on it.
- `npm run build` writes the finished site to `dist`.
- `npm test` checks the types and runs every test.

The host has to answer unknown addresses with `dist/404.html`, and the site has
to be at the root of its domain.

## Modules

| Folder | Job |
| --- | --- |
| `src/home` | The home page, put together from other modules |
| `src/opening-hours` | The opening hours |
| `src/news` | News posts, their list and pages ([how to write one](src/news/README.md)) |
| `src/products` | The products page, prices, the discount and what an order costs |
| `src/layout` | Header, navigation, footer and the look of every page |
| `src/languages` | Which language an address is in, and the same page in the other one |
| `src/not-found` | The page for unknown addresses |
| `src/site-test` | Builds and serves the site for tests |

`src/pages` only gives each page its address, and `src/content.config.ts` only
registers the news posts. Astro requires both there.

## Where to change what

- Write or publish a post: `src/news/posts`; translate it: `src/news/posts-es`
- Opening hours: `src/opening-hours/OpeningHours.astro` (both languages), and the expected hours in its test
- Product or price: `src/products/ProductsPage.astro`, and the expected lists in its test
- Discount: `src/products/order.ts` (its sentence on the home and products pages: `src/products/Discount.astro`), and the expected totals and sentences in the products test
- Any other text: each module has its texts in both languages beside where they are shown
- Navigation, footer, colours: `src/layout`
- New page: a module folder for it, a file in `src/pages` and one in `src/pages/es`,
  a link in `src/layout/Page.astro`
