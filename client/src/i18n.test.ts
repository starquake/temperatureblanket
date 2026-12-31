import { afterEach, expect, test, vi } from "vitest";
import { formatDay, formatMonth, formatTemp, fromBrowser, setLanguage, t } from "./i18n";

// i18n.ts sets the page's title and language as it loads; these tests have no page.
vi.hoisted(() => {
  vi.stubGlobal("document", { title: "", documentElement: {} });
  vi.stubGlobal("navigator", { languages: ["en-GB"] });
});

afterEach(() => setLanguage("en"));

test("starts in the browser's language, or else in English", () => {
  expect(t().todo).toBe("To do");
  expect(fromBrowser(["nl-NL", "en"])).toBe("nl");
  expect(fromBrowser(["NL"])).toBe("nl");
  expect(fromBrowser(["en-GB", "nl"])).toBe("en");
  expect(fromBrowser(["fr-FR", "nl-BE", "en"])).toBe("nl");
  expect(fromBrowser(["fr"])).toBe("en");
  expect(fromBrowser([])).toBe("en");
});

test("writes days, months and temperatures in the chosen language", () => {
  expect(formatDay("2027-01-31", "long")).toMatch(/Sunday.*31.*January/);
  expect(formatMonth("2027-03-01")).toBe("March");
  expect(formatTemp(-1.25)).toMatch(/^-1\.\d°$/);
  setLanguage("nl");
  expect(formatDay("2027-01-31", "long")).toBe("zondag 31 januari");
  expect(formatMonth("2027-03-01")).toBe("maart");
  expect(formatTemp(8)).toBe("8,0°");
});

test("counts one row and more rows", () => {
  expect([t().rowsWaiting(1), t().rowsWaiting(3)]).toEqual(["1 row to make", "3 rows to make"]);
  setLanguage("nl");
  expect([t().rows(1), t().rows(2)]).toEqual(["1 rij", "2 rijen"]);
});

test("names the blanket's year while practising", () => {
  expect(t().practice(2026)).toContain("2027");
});
