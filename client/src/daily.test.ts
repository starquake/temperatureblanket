import { expect, test, vi } from "vitest";
import { cheer, type Cheers, daily, today } from "./daily";

const lines: Cheers = {
  any: ["a0", "a1", "a2", "a3", "a4", "a5"],
  waiting: ["w0", "w1"],
  caughtUp: ["c0", "c1"],
};

test("gives the next line each day, and a line for the mood every fifth day", () => {
  const dates = ["2027-01-01", "2027-01-02", "2027-01-03", "2027-01-04", "2027-01-05", "2027-01-06", "2027-01-10", "2027-01-11"];
  expect(dates.map((d) => cheer(lines, d, "waiting"))).toEqual(["a0", "a1", "a2", "a3", "w0", "a4", "w1", "a2"]);
  expect(cheer(lines, "2027-01-05", "caughtUp")).toBe("c0");
  expect(cheer(lines, "2027-01-05")).toBe("a4");
});

test("stays the same all day, also before the blanket's year", () => {
  expect(cheer(lines, "2026-12-28", "waiting")).toBe(cheer(lines, "2026-12-28", "waiting"));
  expect(lines.any).toContain(cheer(lines, "2026-12-28", "caughtUp"));
  expect(daily(["x", "y", "z"], "2026-12-31")).toBe("z");
  expect(daily(["x", "y", "z"], "2027-01-01")).toBe("x");
});

test("takes today from the local clock", () => {
  expect(today(new Date(2027, 0, 5, 23, 59))).toBe("2027-01-05");
});

test("has every encouragement in both languages", async () => {
  vi.stubGlobal("document", { documentElement: {} });
  const { setLanguage, t } = await import("./i18n");
  const en = t().cheers;
  setLanguage("nl");
  const nl = t().cheers;
  for (const kind of ["any", "waiting", "caughtUp"] as const) {
    expect(nl[kind]).toHaveLength(en[kind].length);
    expect(new Set([...en[kind], ...nl[kind]]).size).toBe(en[kind].length * 2);
  }
  expect(en.any.length + en.waiting.length).toBeGreaterThanOrEqual(30);
});
