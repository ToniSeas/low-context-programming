# Corn & Rye

The bakery website, built with Astro 7, in English and Spanish.

    npm run build     # writes the site to dist/
    npm run preview   # serves the built site
    npm run check     # type check
    npm test

## News

Add a Markdown file to `src/content/news/`. Its name becomes the address:
`summer-bread.md` is `/news/summer-bread/`. Use letters, digits and hyphens.

    ---
    title: Summer bread
    date: 2027-06-01
    draft: true
    ---

    The text of the post.

A draft is left out of the site. Remove the `draft` line to publish it, then build again.
A date in the future does not hold a post back.

### Spanish

To translate a post, add a file with the same name to `src/content/news-es/`. It has a title
and the text only; the date and `draft` come from the English file.

    ---
    title: Pan de verano
    ---

    El texto de la noticia.

Without that file, `/es/news/summer-bread/` shows the English post with a note in Spanish.
In the Spanish text, write prices like `4,80 €` and start links to this site with `/es/`.
A change to an English post does not change its translation, so update both.
If you rename or delete a post, do the same to its translation, or the build stops.

## Other content

Opening hours are in `src/pages/[...lang]/index.astro`, products and prices in
`src/pages/[...lang]/products.astro`, each in both languages. The other words of the pages are in
`src/lib/i18n.ts`.

The discount for large orders is in `src/lib/order.ts`. The sentences about it on the home page
and the products page, in `src/lib/i18n.ts`, name the same numbers, so change them all together.

## Hosting

For unknown addresses the web server has to answer with `dist/404.html`, and for unknown
addresses under `/es/` with `dist/es/404.html`. Some static hosts do both by themselves, others
only the first; on your own server both have to be configured.
