import { describe, expect, it } from "vitest";
import { langOf, switchUrl } from "../src/lib/i18n";
import { formatDate, formatPrice, postUrl } from "../src/lib/posts";

describe("languages", () => {
  it("reads the language from the address", () => {
    expect(["/", "/es/", "/es", "/essays/"].map(langOf)).toEqual(["en", "es", "es", "en"]);
  });

  it("links to the same page in the other language", () => {
    expect(switchUrl("/", "es")).toBe("/es/");
    expect(switchUrl("/es/", "en")).toBe("/");
    expect(switchUrl("/news/harvest-weeks/", "es")).toBe("/es/news/harvest-weeks/");
    expect(switchUrl("/es/products/", "en")).toBe("/products/");
    expect(switchUrl("/404/", "es")).toBe("/es/404.html");
    expect(switchUrl("/es/404/", "en")).toBe("/404.html");
  });

  it("writes addresses, dates and prices the Spanish way", () => {
    expect(postUrl({ id: "harvest-weeks" }, "es")).toBe("/es/news/harvest-weeks/");
    expect(formatDate(new Date("2026-12-15"), "es")).toBe("15 de diciembre de 2026");
    // The space before the euro sign does not break across lines.
    expect(formatPrice(4.8, "es")).toBe("4,80\u00a0€");
    expect(formatPrice(4.8, "en")).toBe("€4.80");
  });
});
