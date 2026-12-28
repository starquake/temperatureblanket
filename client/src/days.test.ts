import { expect, test } from "vitest";
import { type Day, daysBetween, groups } from "./days";

const day = (date: string, band: number, done = false): Day => ({ date, band, done, temp: 0 });

test("groups neighbouring rows of one colour, oldest first", () => {
  const got = groups([
    day("2027-01-01", 3, true),
    day("2027-01-02", 3),
    day("2027-01-03", 3),
    day("2027-01-04", 4),
    day("2027-01-05", 3),
    day("2027-01-06", 3, true), // made already, so the rows around it aren't neighbours
    day("2027-01-07", 3),
  ]);
  expect(got.map((g) => [g.band, g.days.length])).toEqual([[3, 2], [4, 1], [3, 1], [3, 1]]);
});

test("counts days across the change to summer time", () => {
  expect(daysBetween("2027-03-27", "2027-03-29")).toBe(2);
  expect(daysBetween("2027-01-01", "2027-12-31")).toBe(364);
});
