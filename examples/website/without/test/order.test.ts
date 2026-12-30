import { describe, expect, it } from "vitest";
import { orderTotal, parseQuantity } from "../src/lib/order";

describe("order", () => {
  it("adds up the products", () => {
    expect(orderTotal([])).toBe(0);
    expect(orderTotal([{ price: 4.8, quantity: 2 }, { price: 0.6, quantity: 3 }])).toBe(11.4);
  });

  it("takes 15 % off a product from twelve of it on", () => {
    expect(orderTotal([{ price: 3.5, quantity: 11 }])).toBe(38.5);
    expect(orderTotal([{ price: 3.5, quantity: 12 }])).toBe(35.7);
    expect(orderTotal([{ price: 18, quantity: 13 }])).toBe(198.9);
  });

  it("counts each product by itself", () => {
    expect(orderTotal([{ price: 5.2, quantity: 6 }, { price: 3.5, quantity: 6 }])).toBe(52.2);
    expect(orderTotal([{ price: 0.6, quantity: 12 }, { price: 18, quantity: 1 }])).toBe(24.12);
  });

  it("rounds to the cent", () => {
    expect(orderTotal([{ price: 0.33, quantity: 13 }])).toBe(3.65);
  });

  it("reads only whole numbers from 0", () => {
    expect(["", "0", "12"].map(parseQuantity)).toEqual([0, 0, 12]);
    expect(["-1", "2.5", "1e999"].map(parseQuantity)).toEqual([undefined, undefined, undefined]);
  });
});
