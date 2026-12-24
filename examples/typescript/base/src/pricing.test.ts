import { expect, test } from "vitest";
import { shipping } from "./pricing";

test("shipping", () => {
  expect(shipping(50)).toBeGreaterThanOrEqual(0);
});
