# News

One post is one Markdown file directly in `posts/`. Its name is its address:
`posts/plum-season.md` is at `/news/plum-season/`. Renaming the file breaks
links that people have saved.

```
---
title: Plum season
date: 2026-09-12
draft: true
---

The text of the post.
```

`draft: true` keeps a post off the site; remove the line to publish it.
A post with a later date than today is published all the same.
A mistake stops the build and names the file (`collection.ts` has the rules).

## Spanish

The translation of a post is a file of the same name in `posts-es/`, with only
the title above the text:

```
---
title: Temporada de ciruelas
---

El texto de la entrada.
```

The date and `draft` are the post's own. A post without a translation is shown
on the Spanish site in English, with a note. A translation whose post is
missing, for example after renaming only the post, stops the build.

For other modules: `PostList.astro`, `PostArticle.astro`, `posts.ts`, and
`collection.ts` for `src/content.config.ts`.

Left out: files ending in `.markdown` are not read.
