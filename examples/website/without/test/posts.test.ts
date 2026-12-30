import { describe, expect, it } from "vitest";
import { formatDate, postUrl, published } from "../src/lib/posts";

const post = (id: string, date: string, draft = false) => ({ id, data: { date: new Date(date), draft } });

describe("posts", () => {
  it("leaves out drafts and puts the newest first", () => {
    const posts = [post("old", "2026-01-01"), post("draft", "2026-03-01", true), post("new", "2026-02-01")];
    expect(published(posts).map((p) => p.id)).toEqual(["new", "old"]);
  });

  it("builds the address from the file name", () => {
    expect(postUrl({ id: "Summer Bread" })).toBe("/news/Summer%20Bread/");
  });

  it("shows the date as written in the file", () => {
    expect(formatDate(new Date("2026-12-15"))).toBe("15 December 2026");
  });
});
