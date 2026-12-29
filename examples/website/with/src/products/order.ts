/** Whoever orders this many of one product, or more, gets the discount on that product. */
export const discountFrom = 12;
export const discountPercent = 15;

export interface Line {
  euros: number;
  quantity: number;
}

function lineCents({ euros, quantity }: Line): number {
  const percent = quantity >= discountFrom ? 100 - discountPercent : 100;
  // Counting in whole cents keeps binary fractions out of the sum.
  return Math.round((Math.round(euros * 100) * quantity * percent) / 100);
}

/** What the order costs in euros, with the discounts. */
export function orderEuros(lines: Line[]): number {
  return lines.reduce((cents, line) => cents + lineCents(line), 0) / 100;
}
