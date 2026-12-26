/** From this many of the same product, that product is cheaper. */
const discountFrom = 12;
const discountPercent = 15;

export interface Line {
  /** The price of one, in euros. */
  price: number;
  quantity: number;
}

/** What an order costs, in euros. Counted in whole cents, so that the sum is exact. */
export function orderTotal(lines: Line[]): number {
  const cents = lines.reduce((sum, { price, quantity }) => {
    const percent = quantity >= discountFrom ? 100 - discountPercent : 100;
    return sum + Math.round((Math.round(price * 100) * quantity * percent) / 100);
  }, 0);
  return cents / 100;
}
