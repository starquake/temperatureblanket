import { expect, test } from "vitest";
import { fit } from "./picture";

test("brings the longest side down, and never makes a picture larger", () => {
  expect(fit(4032, 3024, 1600)).toEqual([1600, 1200]);
  expect(fit(3024, 4032, 1600)).toEqual([1200, 1600]);
  expect(fit(300, 200, 1600)).toEqual([300, 200]);
  expect(fit(20000, 2, 1600)).toEqual([1600, 1]);
});
