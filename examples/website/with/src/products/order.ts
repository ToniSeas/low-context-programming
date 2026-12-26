/** A product ordered `from` or more times costs `percent` % less. */
export const discount = { from: 12, percent: 15 };

/**
 * What an order costs, in euros. Each line is one product: its price and how many.
 * The `discount` counts for each line by itself. Each line is rounded to the cent.
 */
export function orderTotal(lines: { price: number; quantity: number }[]) {
  let cents = 0;
  for (const { price, quantity } of lines) {
    const percent = quantity >= discount.from ? 100 - discount.percent : 100;
    // Whole cents are multiplied, so that half a cent is exactly half and rounds up.
    cents += Math.round((Math.round(price * 100) * quantity * percent) / 100);
  }
  return cents / 100;
}
