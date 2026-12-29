# News

To write a post, add a Markdown file to `posts/`. Its name becomes the address:
`posts/plum-cake.md` is `/news/plum-cake/`.

```markdown
---
title: "Plum cake is back"
date: 2026-09-04
draft: true
---

The text.
```

`title` and `date` (year-month-day, without quotes) are required. `draft: true`
keeps the post off the site; remove the line to publish it. A draft is only kept
off the website: whoever can read this folder can read it.

## Spanish

To translate a post, add a file with the **same name** to `posts-es/`:
`posts-es/plum-cake.md` is shown at `/es/news/plum-cake/`.

```markdown
---
title: "Vuelve la tarta de ciruelas"
---

El texto.
```

It has only a `title`; date and `draft` are those of the post. Write the path of a
picture from `posts/` as `../posts/picture.jpg`. A post without a translation is
shown on the Spanish site in English, with a note. A changed post doesn't mark its
translation as out of date: change both.

## Mistakes

The build stops at any other line between the `---`, at a date that doesn't exist,
at a file in a subfolder, at a Markdown file that doesn't end in `.md`, at a file
name with `?`, `#` or `%` and at a translation without a post of the same name.

While `npm run dev` runs, restart it after publishing a draft that has a translation.

Left out: a post dated in the future is shown at once. Use `draft: true` to hold it back.

Outside this folder: `src/content.config.ts` registers the posts, and
`src/pages/news/` and `src/pages/es/news/` give the pages their addresses.
