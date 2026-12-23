import { it, expect } from "vitest";
import { reason, total } from "./model";
it("distinguishes zero from unsurveyed", () => {
  expect(
    reason({ Frontier: false, Kind: 0, Danger: 0 }, true, true, 0, 1),
  ).toBe("");
  expect(
    reason({ Frontier: false, Kind: 0, Danger: 0, Rich: 0 }, true, false, 1, 1),
  ).toBe("survey");
});
it("checks cart, cost and tool without hidden data", () => {
  const tile = { Frontier: true };
  expect(reason(tile, false, true, 2, 1)).toBe("fullCart");
  expect(reason(tile, false, false, 2, 1)).toBe("ap");
  expect(reason(tile, false, false, 0, 4)).toBe("depth");
  expect(total([2, 3], [3, 5])).toBe(21);
});
