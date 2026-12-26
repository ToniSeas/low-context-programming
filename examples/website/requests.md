# Requests

Each request goes to a new session, with the environment after it.

## Environment

It is an Astro 7 project in this folder. Its packages are installed outside this folder: `astro`, `@astrojs/check`, `typescript`, `vitest`, and `playwright` with its Chromium. `astro build` has to write the finished site to `dist`. There is no network, and nobody can answer questions.

## Request 1

Make the website of the bakery "Corn & Rye".

- The home page `/` shows the opening hours (Tuesday to Saturday 7:00 to 18:00, Sunday 8:00 to 13:00, Monday closed) and links to the three latest news posts, the newest first.
- `/news/` lists all posts with title and date, the newest first. A post is a Markdown file and has its own page `/news/<name of the file>/`. A post can be marked as a draft, and then it isn't on the site. Write five short posts, one of them a draft.
- `/products/` shows each product with a short description and its price: rye loaf €4.80, corn bread €3.50, roll €0.60, cheesecake €18.00.
- Every page has the same header with the navigation, which marks the current page, and the same footer.
- An address that doesn't exist shows a page with a link to the home page.

## Request 2

The site has to be in Spanish too. The Spanish pages have the same addresses after `/es`, such as `/es/products/`. The addresses of the English pages stay as they are.

- All text of a Spanish page is in Spanish, also dates, prices, products and opening hours. Prices look like "4,80 €" there.
- A post that isn't translated is shown on the Spanish site in English, with a note in Spanish that says so. Translate two of the four published posts, not the other two.
- Every page links to the same page in the other language.

## Request 3

Customers want to know what an order costs. On the products page, in both languages, they enter how many they want of each product and see the total at once. Whoever orders ten or more of the same product gets 10 % off that product. The page also says so in a sentence.

The field of each product is labelled with the name of the product, and the total is in an element with the role `status`. Amounts are rounded to the cent.

## Request 4

The discount changes: from now on it is 15 %, for twelve or more of the same product. The rye loaf costs €5.20 now. And the home page should mention the discount too, in both languages.
