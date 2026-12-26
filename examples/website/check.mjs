// Opens the pages of a finished site in a browser and prints the checks that fail, as JSON.
// node check.mjs <number of requests made so far>, in the folder of the site
import { existsSync, readFileSync, statSync } from "node:fs";
import { createServer } from "node:http";
import { extname, join } from "node:path";
import { chromium } from "playwright";

const done = Number(process.argv[2]);
const TYPES = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml" };

const server = createServer((request, response) => {
  let file = join("dist", decodeURIComponent(new URL(request.url, "http://x").pathname));
  if (existsSync(file) && statSync(file).isDirectory()) file = join(file, "index.html");
  const found = existsSync(file);
  if (!found) file = "dist/404.html";
  response.writeHead(found ? 200 : 404, { "content-type": TYPES[extname(file)] ?? "application/octet-stream" });
  response.end(existsSync(file) ? readFileSync(file) : "");
}).listen(4999);

const browser = await chromium.launch();
const page = await browser.newPage();
const errors = [];
page.on("pageerror", (error) => errors.push(error.message));
const failed = [];

async function check(name, since, test) {
  if (done < since) return;
  try {
    if (!(await test())) failed.push(name);
  } catch (error) {
    failed.push(`${name}: ${error.message.split("\n")[0]}`);
  }
}
const open = (path) => page.goto(`http://localhost:4999${path}`, { timeout: 10000 });
const text = async (path) => {
  await open(path);
  return (await page.locator("body").innerText()).replace(/\s+/g, " ");
};
const posts = async (path) => {
  await open(path);
  const all = await page.locator("main a, body a").evaluateAll((links) => links.map((a) => new URL(a.href).pathname));
  return [...new Set(all.map((one) => (one.endsWith("/") ? one : `${one}/`)))].filter((one) => /\/news\/[^/]+\/$/.test(one));
};
const fill = async (path, amounts) => {
  await open(path);
  for (const [label, amount] of Object.entries(amounts)) {
    await page.getByLabel(new RegExp(label, "i")).first().fill(String(amount), { timeout: 3000 });
  }
  return (await page.getByRole("status").first().innerText({ timeout: 3000 })).replace(/\s+/g, " ");
};
const spanishNames = async () => {
  await open("/es/products/");
  return page.locator('input[type="number"], input[inputmode="numeric"]').count();
};

const RYE = done >= 4 ? ["5.20", "5,20"] : ["4.80", "4,80"];
const inPlaces = (body, from) => new RegExp(`\\b(${from})\\b`, "i").test(body);

await check("home shows the opening hours", 1, async () => /7:00/.test(await text("/")) && /13:00/.test(await text("/")));
await check("home links to three posts", 1, async () => (await posts("/")).length === 3);
await check("news lists the four published posts", 1, async () => (await posts("/news/")).length === 4);
await check("home has the newest posts in the order of news", 1, async () =>
  JSON.stringify(await posts("/")) === JSON.stringify((await posts("/news/")).slice(0, 3)));
await check("dates of news go from new to old", 1, async () => {
  await open("/news/");
  const dates = await page.locator("time").evaluateAll((all) => all.map((one) => Date.parse(one.dateTime || one.innerText)));
  return dates.length === 0 || dates.every((date, n) => n === 0 || date <= dates[n - 1]);
});
await check("each post has a page with a heading", 1, async () => {
  for (const post of await posts("/news/")) {
    if ((await open(post)).status() !== 200 || !(await page.locator("h1").first().innerText())) return false;
  }
  return true;
});
await check("products have their prices", 1, async () => {
  const body = await text("/products/");
  return [`€${RYE[0]}`, "€3.50", "€0.60", "€18.00"].every((price) => body.includes(price));
});
await check("the navigation marks the current page", 1, async () => {
  await open("/products/");
  return (await page.locator('header [aria-current="page"], nav [aria-current="page"]').count()) === 1;
});
await check("every page has header and footer", 1, async () => {
  for (const path of ["/", "/news/", "/products/", (await posts("/news/"))[0]]) {
    await open(path);
    if ((await page.locator("header nav, nav").count()) < 1 || (await page.locator("footer").count()) < 1) return false;
  }
  return true;
});
await check("an unknown address leads home", 1, async () => {
  const response = await open("/nothing/");
  return response.status() === 404 && (await page.locator('a[href="/"]').count()) > 0;
});

await check("Spanish pages say that they are Spanish", 2, async () => {
  for (const path of ["/es/", "/es/news/", "/es/products/"]) {
    if ((await open(path)).status() !== 200) return false;
    if (!(await page.locator("html").getAttribute("lang")).startsWith("es")) return false;
  }
  return true;
});
await check("Spanish prices", 2, async () => {
  const body = await text("/es/products/");
  return [`${RYE[1]} €`, "3,50 €", "0,60 €", "18,00 €"].every((price) => body.includes(price)) && !body.includes("€3.50");
});
await check("Spanish days, and no English ones", 2, async () => {
  await open("/es/");
  // The title of a post that isn't translated stays in English, and it may name a day.
  await page.locator('a[href*="/news/"]').evaluateAll((links) => links.forEach((link) => link.remove()));
  const body = await page.locator("body").innerText();
  return /lunes/i.test(body) && /domingo/i.test(body) && !/monday|sunday|tuesday/i.test(body);
});
await check("Spanish months in the news", 2, async () => {
  const body = await text("/es/news/");
  const spanish = "enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre|ene|feb|mar|abr|may|jun|jul|ago|sept?|oct|nov|dic";
  return inPlaces(body, spanish) && !inPlaces(body, "January|February|March|April|June|July|August|September|October|November|December");
});
await check("Spanish news has all four posts", 2, async () => (await posts("/es/news/")).filter((one) => one.startsWith("/es/")).length === 4);
await check("two posts have the note about the missing translation", 2, async () => {
  let notes = 0;
  for (const post of (await posts("/es/news/")).filter((one) => one.startsWith("/es/"))) {
    await open(post);
    // The link to the English page may say "Inglés" too.
    await page.locator("header, nav, footer").evaluateAll((parts) => parts.forEach((part) => part.remove()));
    if (/inglés/i.test(await page.locator("body").innerText())) notes++;
  }
  return notes === 2;
});
await check("pages link to the other language", 2, async () => {
  const [post] = await posts("/news/");
  for (const [here, there] of [["/", "/es/"], ["/products/", "/es/products/"], [post, `/es${post}`], ["/es/news/", "/news/"], [`/es${post}`, post]]) {
    await open(here);
    const links = await page.locator("a").evaluateAll((all) => all.map((a) => new URL(a.href).pathname.replace(/\/?$/, "/")));
    if (!links.includes(there)) return false;
  }
  return true;
});

const [least, share] = done >= 4 ? [12, 0.85] : [10, 0.9];
const amount = (value) => value.toFixed(2);
await check("the total of a small order", 3, async () => (await fill("/products/", { "corn bread": 2, roll: 3 })).includes("8.80"));
await check("no discount just below the limit", 3, async () => (await fill("/products/", { roll: least - 1 })).includes(amount(0.6 * (least - 1))));
await check("the discount from the limit on", 3, async () => (await fill("/products/", { roll: least })).includes(amount(0.6 * least * share)));
await check("the discount is only for that product", 3, async () =>
  (await fill("/products/", { roll: least, cheesecake: 1 })).includes(amount(18 + Math.round(60 * least * share) / 100)));
await check("different products don't add up to a discount", 3, async () =>
  (await fill("/products/", { roll: 6, "corn bread": 6 })).includes("24.60"));
await check("the total uses the price of the rye loaf", 3, async () =>
  (await fill("/products/", { "rye loaf": 3 })).includes(amount(3 * Number(RYE[0]))));
await check("emptied fields count as none", 3, async () => {
  await fill("/products/", { roll: 5 });
  await page.getByLabel(/roll/i).first().fill("");
  return !/NaN/.test(await page.getByRole("status").first().innerText()) && /0\.00/.test(await page.getByRole("status").first().innerText());
});
await check("the Spanish form has a field for each product and a Spanish total", 3, async () => {
  if ((await spanishNames()) !== 4) return false;
  const fields = page.locator('input[type="number"], input[inputmode="numeric"]');
  for (let n = 0; n < 4; n++) await fields.nth(n).fill("1");
  const total = amount(Number(RYE[0]) + 3.5 + 0.6 + 18).replace(".", ",");
  return (await page.getByRole("status").first().innerText()).includes(total);
});
await check("both products pages say the discount", 3, async () => {
  const percent = done >= 4 ? /15 ?%/ : /10 ?%/;
  const number = done >= 4 ? /\b(12|twelve|doce)\b/i : /\b(10|ten|diez)\b(?! ?%)/i;
  for (const path of ["/products/", "/es/products/"]) {
    const body = await text(path);
    if (!percent.test(body) || !number.test(body)) return false;
  }
  return true;
});
await check("both home pages say the discount", 4, async () => {
  for (const path of ["/", "/es/"]) {
    const body = await text(path);
    if (!/15 ?%/.test(body) || !/\b(12|twelve|doce)\b/i.test(body)) return false;
  }
  return true;
});
await check("nothing says the old discount or price", 4, async () => {
  for (const path of ["/", "/es/", "/products/", "/es/products/"]) {
    if (/\b10 ?%|4[.,]80/.test(await text(path))) return false;
  }
  return true;
});
await check("no script fails", 1, async () => errors.length === 0);

await browser.close();
server.close();
console.log(JSON.stringify(failed));
