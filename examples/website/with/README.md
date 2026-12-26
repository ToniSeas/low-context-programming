# Corn & Rye

The website of the bakery Corn & Rye: opening hours, news and products, in English and, after `/es`, in Spanish. It is built with Astro into `dist/`.

- `npm run dev` shows the site while you work on it.
- `npm run build` writes the finished site to `dist/`.
- `npm test` checks the types and runs every test (about 1 to 3 minutes).

The packages are installed outside this folder, so there is nothing to install here.

## Modules

| Folder | What it is for |
|---|---|
| `src/language` | Which language a page is in, and the addresses in each |
| `src/news` | The posts, leaving out drafts, their lists and their pages |
| `src/opening-hours` | When the bakery is open |
| `src/products` | What the bakery sells, the prices, and what an order costs |
| `src/layout` | Header with navigation, footer and styles of every page |
| `src/not-found` | The page for an address that doesn't exist |
| `src/testing` | Builds and serves the site for the tests |

Astro requires two things outside the modules: `src/pages` (one file for each address, which only puts modules together) and `src/content.config.ts` (names the collections of the modules).

## Usual changes

| To | Change |
|---|---|
| Write a post | Add a `.md` file to `src/news/posts`, see below |
| Translate a post | Add a file of the same name to `src/news/posts/es`, see below |
| Change a text | The module that shows it, in both languages (`texts.ts` or the `.astro` file) |
| Change opening hours | `src/opening-hours/OpeningHours.astro` in both languages, and its test |
| Change a product or price | `src/products/ProductList.astro` (a price is written once), and its tests |
| Change the discount for large orders | `src/products/order.ts` (the sentence on the home and products pages takes its numbers from there), and `src/products/order.test.ts` |
| Add a page to the navigation | a file in `src/pages/[...lang]`, and `src/layout/Header.astro` |
| Change the footer or colours | `src/layout` |

## Writing a post

The name of the file is the address: `summer.md` is `/news/summer/`. Use letters, digits, `-` and `_`.

```markdown
---
title: Our summer hours
date: 2026-06-01
draft: true
---

The text, in Markdown.
```

A post with `draft: true` isn't on the site. Remove the line to publish it. A misspelt field, or a date not written as year-month-day, stops the build.

## Translating a post

Add a file with the same name to `src/news/posts/es`: `summer.md` there is shown at `/es/news/summer/`. It has only the title and the text. The date and `draft` are the post's own.

```markdown
---
title: Nuestro horario de verano
---

El texto, en Markdown.
```

A post without a translation is shown on the Spanish site in English, with a note. A translation whose name matches no post, or with another field, stops the build. In a translation, write links to pages of the site with `/es`, and paths to pictures from the folder `es`.

## For a person to check

- Look at the pages on a phone and on a computer. On the products page, the name of a product is also the label of the field below its price: is it clear what to type there? The total is below the list, so on a phone it may be out of sight while typing.
- Check the wording of the product descriptions, the five posts and the footer. They were made up.
- Have someone who speaks Spanish read the Spanish pages. The Spanish is written for Spain.
- `src/news/posts` starts with five posts, of which `spring-rolls.md` is the draft.
- On the web server, set `404.html` as the page for unknown addresses, if it doesn't do that by itself.
- After putting the site on the web server, open an unknown address under `/es/`. It should be in Spanish.

## Assumptions

- The discount counts each product by itself, and the amount of each product is rounded to the cent before they are added.
- The total is only shown. The page takes no orders.
- The site is at the root of its domain.
- A post with a date in the future is on the site at once.
- On the page of a post, the navigation marks News. On the page for an unknown address it marks nothing.

## Left out

- Without JavaScript, the fields are there but no total is shown.
- There is no highest number to order. A number with hundreds of digits gives a total that makes no sense.
- Posts in folders inside `src/news/posts` (other than the translations in `es`), or not ending in `.md`, are ignored.
- A mistake in a draft, such as a picture that isn't there yet, stops the build like a mistake in any post.
- Names of post files with `#`, `?` or `%` don't work.
- Posts of the same day are in no particular order.
- Without JavaScript, an unknown address under `/es/` shows the English page for unknown addresses, and the link to the other language on that page leads to a home page.
- A translation that is older than a change to its post isn't noticed.
- Links in the English text of an untranslated post lead to English pages.
- The tests aren't type-checked, because the types of Node aren't installed.
- The tests need port 4329 to be free.
