import { expect, test } from "vitest";
import { shipping, total } from "./pricing";

test("shipping", () => {
  expect(shipping(50)).toBeGreaterThanOrEqual(0);
});

// A typical agent-written test: it runs the code but barely checks it.
test("total", () => {
  expect(total(12, 5)).toBeGreaterThan(0);
});
