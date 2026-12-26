import type { Page } from "playwright";
import { expect, test } from "vitest";
import { useBrowser } from "../testing/browser";
import { orderTotal } from "./order";

const open = useBrowser();
const see = "see src/products";

/** The text of the total, with ordinary spaces. */
const total = async (page: Page) => (await page.getByRole("status").innerText()).replace(/\u00a0/g, " ");

async function order(address: string, quantities: Record<string, string>) {
  const { page } = await open(address);
  for (const [product, quantity] of Object.entries(quantities)) {
    await page.getByLabel(product, { exact: true }).fill(quantity);
  }
  return page;
}

test.each([
  ["/products/", ["Rye loaf", "Corn bread", "Roll", "Cheesecake"], "Total: €0.00"],
  ["/es/products/", ["Pan de centeno", "Pan de maíz", "Panecillo", "Tarta de queso"], "Total: 0,00 €"],
])("%s has an empty field for each product and a total of zero", async (address, products, zero) => {
  const { page } = await open(address);
  for (const product of products) {
    expect(await page.getByLabel(product, { exact: true }).inputValue(), `${product}, ${see}`).toBe("");
  }
  expect(await total(page), see).toBe(zero);
});

test.each<[string, Record<string, string>, string]>([
  ["/products/", { "Rye loaf": "2", Roll: "3" }, "€12.20"],
  ["/products/", { "Corn bread": "1", Cheesecake: "2" }, "€39.50"],
  ["/es/products/", { "Pan de centeno": "2", Panecillo: "3" }, "12,20 €"],
  ["/es/products/", { "Pan de maíz": "1", "Tarta de queso": "2" }, "39,50 €"],
])("%s shows the total of %j", async (address, quantities, amount) => {
  expect(await total(await order(address, quantities)), see).toBe(`Total: ${amount}`);
});

test.each<[Record<string, string>, string]>([
  [{ Roll: "11" }, "€6.60"],
  [{ Roll: "12" }, "€6.12"],
  [{ Roll: "13" }, "€6.63"],
  [{ Roll: "12", Cheesecake: "1" }, "€24.12"],
  [{ Roll: "11", "Rye loaf": "11" }, "€63.80"],
  [{ "Rye loaf": "12" }, "€53.04"],
])("twelve or more of a product take 15 percent off that product: %j costs %s", async (quantities, amount) => {
  expect(await total(await order("/products/", quantities)), see).toBe(`Total: ${amount}`);
});

test.each([
  [[{ price: 0.45, quantity: 14 }], 5.36],
  [[{ price: 0.45, quantity: 14 }, { price: 0.45, quantity: 14 }], 10.72],
  [[{ price: 0.57, quantity: 3 }, { price: 0.1, quantity: 1 }], 1.81],
])("the amount of each product is rounded to the cent: %j costs %d", (lines, amount) => {
  expect(orderTotal(lines), see).toBe(amount);
});

test("an emptied field counts as zero", async () => {
  const page = await order("/products/", { Roll: "2", Cheesecake: "1" });
  await page.getByLabel("Roll", { exact: true }).fill("");
  expect(await total(page), see).toBe("Total: €18.00");
});

test.each([
  ["/products/", "Roll", "Rye loaf", "Enter whole numbers, 0 or more.", "Total: €5.20"],
  ["/es/products/", "Panecillo", "Pan de centeno", "Escribe números enteros, 0 o más.", "Total: 5,20 €"],
])("%s asks for a whole number instead of showing a total", async (address, field, otherField, message, corrected) => {
  const page = await order(address, { [otherField]: "1" });
  const input = page.getByLabel(field, { exact: true });
  // Typed key by key, as a customer does. "1.000" is how a thousand is written in Spain.
  for (const wrong of ["-1", "2.5", "2,5", "1.000", "1e3", "two"]) {
    await input.fill("");
    await input.pressSequentially(wrong);
    expect(await total(page), `${wrong}, ${see}`).toBe(message);
  }
  await input.fill("0");
  expect(await total(page), see).toBe(corrected);
});

test("after going back to the page, the total matches the fields", async () => {
  const page = await order("/products/", { Roll: "3" });
  await page.locator("header nav").getByRole("link", { name: "Home" }).click();
  await page.waitForURL((url) => url.pathname === "/");
  await page.goBack();
  await page.waitForLoadState("load");
  const kept = await page.getByLabel("Roll", { exact: true }).inputValue();
  expect(await total(page), see).toBe(kept === "3" ? "Total: €1.80" : "Total: €0.00");
});

const english = "Order 12 or more of the same product and get 15% off that product.";
const spanish = "Si pides 12 o más unidades del mismo producto, tienes un 15 % de descuento en ese producto.";

test.each([
  ["/", english],
  ["/es/", spanish],
  ["/products/", english],
  ["/es/products/", spanish],
])("%s says that twelve or more of a product are cheaper", async (address, sentence) => {
  const { page } = await open(address);
  const shown = (await page.locator("main").innerText()).replace(/\u00a0/g, " ");
  expect(shown, see).toContain(sentence);
});
