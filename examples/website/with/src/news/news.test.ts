import { afterAll, beforeAll, describe, expect, test } from "vitest";
import { buildSite, openSite, post, type Site } from "../../testing/site";

const where = "see src/news";

describe("a site with posts", () => {
  let site: Site;
  beforeAll(async () => {
    site = await openSite({
      "a-oldest.md": post("Oldest", "2025-01-05"),
      "b-newest.md": post("Newest", "2026-03-01", "", "Some **bold** words."),
      "c-second.md": post("Second", "2026-02-01", "draft: false\n"),
      "Third one_v.2.md": post("Third", "2026-01-31"),
      "secret.md": post("Secrettitle", "2027-01-01", "draft: true\n", "Secretbody"),
    });
  });
  afterAll(() => site?.close());

  const links = async (address: string) => {
    const page = await site.visit(address);
    return page
      .locator("main .posts a")
      .evaluateAll((all) => all.map((a) => `${a.textContent} ${a.getAttribute("href")}`));
  };

  test("the home page links to the three latest posts, the newest first", async () => {
    expect(await links("/"), where).toEqual([
      "Newest /news/b-newest/",
      "Second /news/c-second/",
      "Third /news/Third%20one_v.2/",
    ]);
  });

  test("the news page lists all posts, the newest first", async () => {
    expect(await links("/news/"), where).toEqual([
      "Newest /news/b-newest/",
      "Second /news/c-second/",
      "Third /news/Third%20one_v.2/",
      "Oldest /news/a-oldest/",
    ]);
  });

  test("the news page shows the date of each post", async () => {
    const page = await site.visit("/news/");
    expect(await page.locator("main .posts time").allInnerTexts(), where).toEqual([
      "1 March 2026",
      "1 February 2026",
      "31 January 2026",
      "5 January 2025",
    ]);
  });

  test("a post has its own page, with its Markdown rendered", async () => {
    const page = await site.visit("/news/b-newest/");
    expect(await page.locator("h1").innerText(), where).toBe("Newest");
    expect(await page.locator("main time").innerText(), where).toBe("1 March 2026");
    expect(await page.locator("main strong").innerText(), where).toBe("bold");
  });

  test("the name of the file is kept in the address as it is", async () => {
    const page = await site.visit("/news/Third%20one_v.2/");
    expect(await page.locator("h1").innerText(), where).toBe("Third");
  });

  test("a draft is nowhere on the site", async () => {
    const files = await site.allFiles();
    expect(files.filter((text) => /secret(title|body)|news\/secret/i.test(text)), where).toEqual([]);
  });
});

describe("a site without published posts", () => {
  let site: Site;
  beforeAll(async () => {
    site = await openSite({ "x.md": post("X", "2026-01-01", "draft: true\n") });
  });
  afterAll(() => site?.close());

  test.each(["/", "/news/"])("%s says that there is no news yet", async (address) => {
    const page = await site.visit(address);
    expect(await page.locator("main").innerText(), where).toContain("No news yet.");
  });
});

describe("a mistake in a post stops the build and names the file", () => {
  test.each([
    ["a misspelled draft mark", "oops.md", post("T", "2026-01-01", "drfat: true\n")],
    ["a draft mark that is not true or false", "oops.md", post("T", "2026-01-01", "draft: maybe\n")],
    ["a missing title", "oops.md", "---\ndate: 2026-01-01\n---\n"],
    ["an empty date", "oops.md", post("T", "")],
    ["a post in a folder", "2026/oops.md", post("T", "2026-01-01")],
    ["a # in the file name", "oops#1.md", post("T", "2026-01-01")],
  ])("%s", async (_, file, text) => {
    await expect(buildSite({ [file]: text }), where).rejects.toThrow("oops");
  });
});

describe("the Spanish news", () => {
  let site: Site;
  beforeAll(async () => {
    site = await openSite(
      {
        "old.md": post("Old", "2025-01-05", "", "English **words**."),
        "Third one_v.2.md": post("Third", "2026-01-31"),
        "new.md": post("New", "2026-03-01"),
        "secret.md": post("Hidden", "2027-01-01", "draft: true\n"),
      },
      {
        "new.md": "---\ntitle: Nuevo\n---\n\nUnas **palabras**.\n",
        "Third one_v.2.md": "---\ntitle: Tercero\n---\n\nTexto.\n",
        "secret.md": "---\ntitle: Secretotitulo\n---\n\nSecretotexto\n",
      },
    );
  });
  afterAll(() => site?.close());

  const items = async (address: string) => {
    const page = await site.visit(address);
    return page.locator("main .posts li").evaluateAll((all) =>
      all.map((li) => {
        const link = li.querySelector("a")!;
        const rest = [...li.querySelectorAll("time, .note")].map((e) => e.textContent);
        return [link.textContent, link.getAttribute("href"), link.getAttribute("lang"), ...rest];
      }),
    );
  };

  test.each(["/es/", "/es/news/"])("%s lists the posts, and marks those still in English", async (address) => {
    expect(await items(address), where).toEqual([
      ["Nuevo", "/es/news/new/", null, "1 de marzo de 2026"],
      ["Tercero", "/es/news/Third%20one_v.2/", null, "31 de enero de 2026"],
      ["Old", "/es/news/old/", "en", "5 de enero de 2025", "(en inglés)"],
    ]);
  });

  test("a translated post is shown in Spanish, without a note", async () => {
    const page = await site.visit("/es/news/new/");
    expect(await page.locator("h1").innerText(), where).toBe("Nuevo");
    expect(await page.locator("main time").innerText(), where).toBe("1 de marzo de 2026");
    expect(await page.locator("main strong").innerText(), where).toBe("palabras");
    expect(await page.locator("main .note").count(), where).toBe(0);
  });

  test("a post without translation is shown in English, with a note in Spanish", async () => {
    const page = await site.visit("/es/news/old/");
    expect(await page.locator("h1[lang=en]").innerText(), where).toBe("Old");
    expect(await page.locator("main [lang=en] strong").innerText(), where).toBe("words");
    expect(await page.locator("main .note").innerText(), where).toBe(
      "Esta entrada todavía no está traducida; se muestra en inglés.",
    );
  });

  test("an English post stays in English", async () => {
    const page = await site.visit("/news/new/");
    expect(await page.locator("h1").innerText(), where).toBe("New");
    expect(await page.locator("main .note").count(), where).toBe(0);
  });

  test("the translation of a draft is nowhere on the site", async () => {
    const files = await site.allFiles();
    expect(files.filter((text) => /secreto(titulo|texto)/i.test(text)), where).toEqual([]);
  });
});

describe("the Spanish site without published posts", () => {
  let site: Site;
  beforeAll(async () => {
    site = await openSite({ "x.md": post("X", "2026-01-01", "draft: true\n") });
  });
  afterAll(() => site?.close());

  test.each(["/es/", "/es/news/"])("%s says that there is no news yet", async (address) => {
    const page = await site.visit(address);
    expect(await page.locator("main").innerText(), where).toContain("Todavía no hay noticias.");
  });
});

describe("a mistake in a translation stops the build and names the file", () => {
  const spanish = "---\ntitle: T\n---\n";
  test.each([
    ["a translation of no post", "oops.md", spanish],
    ["a date, which only the post has", "oops.md", "---\ntitle: T\ndate: 2026-01-01\n---\n"],
    ["a missing title", "oops.md", "---\n---\nTexto.\n"],
    ["a translation in a folder", "2026/oops.md", spanish],
  ])("%s", async (name, file, text) => {
    // where the post exists, only the mistake named can stop the build
    const posts: Record<string, string> = { "one.md": post("One", "2026-01-01") };
    if (name !== "a translation of no post") posts["oops.md"] = post("Oops", "2026-01-01");
    await expect(buildSite(posts, { [file]: text }), where).rejects.toThrow("oops");
  });
});
