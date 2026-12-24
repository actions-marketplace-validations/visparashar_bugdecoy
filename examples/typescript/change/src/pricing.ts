/** Shipping is free above 100. */
export function shipping(total: number): number {
  return total > 100 ? 0 : 5;
}

/** The order total; orders of 10 or more items get 10% off. */
export function total(quantity: number, unitPrice: number): number {
  let amount = quantity * unitPrice;
  if (quantity >= 10) {
    amount = amount * 0.9;
  }
  return amount;
}
