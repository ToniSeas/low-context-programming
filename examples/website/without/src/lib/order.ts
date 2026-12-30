/** From this many of the same product on, that product is cheaper. */
export const DISCOUNT_FROM = 12;
const DISCOUNT_PERCENT = 15;

/** What an order costs, in euros. Counted in cents, and each product is rounded to the cent. */
export function orderTotal(lines: { price: number; quantity: number }[]) {
  const cents = lines.reduce((sum, { price, quantity }) => {
    const percent = quantity >= DISCOUNT_FROM ? 100 - DISCOUNT_PERCENT : 100;
    return sum + Math.round((Math.round(price * 100) * quantity * percent) / 100);
  }, 0);
  return cents / 100;
}

/** The number in a quantity field. An empty field is none; anything but a whole number from 0 is undefined. */
export function parseQuantity(value: string) {
  const quantity = Number(value);
  return Number.isSafeInteger(quantity) && quantity >= 0 ? quantity : undefined;
}
