export const discountFrom = 12;
export const discountPercent = 15;

/** What an order costs in cents. Each line is one product: its price and a whole number of it. */
export function orderCents(lines: { cents: number; count: number }[]) {
  return lines.reduce((sum, line) => sum + lineCents(line.cents, line.count), 0);
}

function lineCents(cents: number, count: number) {
  const percent = count >= discountFrom ? 100 - discountPercent : 100;
  // multiplying before dividing keeps half a cent exact, so it is rounded up
  return Math.round((cents * count * percent) / 100);
}
