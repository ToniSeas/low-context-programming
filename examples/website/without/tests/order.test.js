import { describe, expect, it } from 'vitest';
import { orderTotal } from '../src/lib/order';

describe('order total', () => {
  it('adds up the products', () => {
    expect(orderTotal([])).toBe(0);
    expect(orderTotal([{ price: 5.2, quantity: 2 }, { price: 0.6, quantity: 3 }])).toBe(12.2);
  });

  it('takes 15 % off a product from twelve of it', () => {
    expect(orderTotal([{ price: 0.6, quantity: 11 }])).toBe(6.6);
    expect(orderTotal([{ price: 0.6, quantity: 12 }])).toBe(6.12);
    expect(orderTotal([{ price: 18, quantity: 13 }])).toBe(198.9);
  });

  it('counts each product on its own', () => {
    expect(orderTotal([{ price: 5.2, quantity: 6 }, { price: 3.5, quantity: 6 }])).toBe(52.2);
    expect(orderTotal([{ price: 5.2, quantity: 12 }, { price: 3.5, quantity: 1 }])).toBe(56.54);
  });

  it('rounds to the cent', () => {
    expect(orderTotal([{ price: 0.33, quantity: 13 }])).toBe(3.65);
  });
});
