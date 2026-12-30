import { afterAll, beforeAll, expect, test } from "vitest";
import { openSite, type Site } from "../../testing/site";
import { orderCents } from "./total";

let site: Site;
beforeAll(async () => void (site = await openSite()));
afterAll(() => site?.close());

const where = "see src/order";

/** Fills in the fields by product name and returns the total as shown. */
async function totalOf(address: string, counts: Record<string, string>) {
  const page = await site.visit(address);
  for (const [name, count] of Object.entries(counts)) {
    await page.getByLabel(name, { exact: true }).pressSequentially(count);
  }
  // prices have a non-breaking space before the €
  return (await page.getByRole("status").innerText()).replace(/\u00a0/g, " ");
}

test.each([
  ["nothing ordered", {}, "€0.00"],
  ["several products are added up", { "Rye loaf": "2", "Corn bread": "1", Roll: "3", Cheesecake: "1" }, "€33.70"],
  ["eleven of a product cost the full price", { "Rye loaf": "11" }, "€57.20"],
  ["twelve of a product get 15% off", { "Rye loaf": "12" }, "€53.04"],
  ["more than twelve get 15% off", { Cheesecake: "13" }, "€198.90"],
  ["only the product ordered twelve times gets 15% off", { Roll: "12", "Corn bread": "2" }, "€13.12"],
  ["different products are not counted together", { Roll: "6", "Corn bread": "6" }, "€24.60"],
])("%s", async (_, counts: Record<string, string>, total) => {
  expect(await totalOf("/products/", counts), where).toBe(total);
});

test("the Spanish page shows the total in Spanish", async () => {
  expect(await totalOf("/es/products/", { "Tarta de queso": "1", "Pan de maíz": "12" }), where).toBe("53,70 €");
});

test("the total follows a changed and an emptied field", async () => {
  await totalOf("/products/", { Roll: "3" });
  const page = await site.visit("/products/");
  const field = page.getByLabel("Roll", { exact: true });
  const status = page.getByRole("status");
  await field.fill("4");
  expect(await status.innerText(), where).toBe("€2.40");
  await field.fill("");
  expect(await status.innerText(), where).toBe("€0.00");
});

test.each(["-1", "2.5", "e"])("no total is shown while a field holds %s", async (count) => {
  expect(await totalOf("/products/", { "Rye loaf": "1", Roll: count }), where).toBe("—");
});

test("after going back to the page, the total matches the fields", async () => {
  await totalOf("/products/", { "Rye loaf": "2" });
  const page = await site.visit("/news/");
  await page.goBack();
  const count = Number(await page.getByLabel("Rye loaf", { exact: true }).inputValue());
  expect(await page.getByRole("status").innerText(), where).toBe(`€${(count * 5.2).toFixed(2)}`);
});

const english = "Order 12 or more of the same product and get 15% off that product.";
const spanish = "Si pides 12 o más unidades del mismo producto, tienes un 15 % de descuento en ese producto.";

test.each([
  ["/", english],
  ["/products/", english],
  ["/es/", spanish],
  ["/es/products/", spanish],
])("%s says that twelve of a product get 15 percent off", async (address, sentence) => {
  const page = await site.visit(address);
  expect(await page.locator("main").innerText(), where).toContain(sentence);
});

// today no price leaves a fraction of a cent, so the page can not show this
test("a discounted product is rounded to the cent", () => {
  expect(orderCents([{ cents: 33, count: 13 }]), where).toBe(365);
  expect(orderCents([{ cents: 30, count: 13 }]), where).toBe(332);
});
