import { expect, test } from "vitest";
import { shipping, total } from "./pricing";

test("shipping", () => {
  expect(shipping(50)).toBeGreaterThanOrEqual(0);
});

test.each([
  [9, 45],
  [10, 45],
  [11, 49.5],
])("total(%i, 5) applies the discount from ten items", (quantity, expected) => {
  expect(total(quantity, 5)).toBeCloseTo(expected);
});
