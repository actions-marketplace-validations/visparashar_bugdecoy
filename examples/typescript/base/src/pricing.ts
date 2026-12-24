/** Shipping is free above 100. */
export function shipping(total: number): number {
  return total > 100 ? 0 : 5;
}
