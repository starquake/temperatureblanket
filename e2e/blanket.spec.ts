import { expect, logIn, test } from "./app.ts";

test("only lets someone in with the right password", async ({ page, app }) => {
  await logIn(page, app, "wrong");
  await expect(page.getByRole("alert")).toHaveText("That name or password isn't right.");

  await logIn(page, app);
  await expect(page.getByRole("heading", { name: "10 rows to make" })).toBeVisible();

  await page.getByRole("button", { name: "Log out" }).click();
  await expect(page.getByRole("button", { name: "Log in" })).toBeVisible();
  await page.goto(app);
  await expect(page.getByRole("button", { name: "Log in" })).toBeVisible();
});

test("ticks rows off, undoes it, and remembers", async ({ page, app }) => {
  await logIn(page, app);
  const next = page.getByRole("region", { name: "Next up" });
  await expect(next.getByRole("heading")).toHaveText("1 row Emperor");

  await next.getByRole("button", { name: "1 row done" }).click();
  await expect(next.getByRole("heading")).toHaveText("2 rows Plum");
  await next.getByRole("button", { name: "Both done" }).click();
  await expect(page.getByRole("heading", { name: "7 rows to make" })).toBeVisible();
  await expect(page.getByText("3 of 365 rows done")).toBeVisible();

  await page.getByRole("button", { name: "Undo" }).click();
  await expect(next.getByRole("heading")).toHaveText("2 rows Plum");

  await page.reload();
  await expect(page.getByRole("heading", { name: "9 rows to make" })).toBeVisible();
});

test("ticks and unticks a day in the list", async ({ page, app }) => {
  await logIn(page, app);
  await page.getByRole("button", { name: "Days" }).click();
  await expect(page.getByRole("checkbox")).toHaveCount(10);

  const box = page.getByRole("listitem").filter({ hasText: "Shrimp" }).getByRole("checkbox");
  await box.click();
  await expect(box).toBeChecked();
  await page.reload();
  await page.getByRole("button", { name: "Days" }).click();
  await expect(box).toBeChecked();
  await box.click();
  await expect(box).not.toBeChecked();
});

test("shows which day a row of the blanket is", async ({ page, app }) => {
  await logIn(page, app);
  await page.getByRole("button", { name: "Blanket" }).click();
  await page.locator(".blanket").click({ position: { x: 100, y: 1 } });
  await expect(page.getByText("1 January")).toBeVisible();
  await expect(page.getByText("Emperor · Not made yet")).toBeVisible();
});

test("shows the colour for each temperature, warmest first", async ({ page, app }) => {
  await logIn(page, app);
  await page.getByRole("button", { name: "Colours" }).click();
  const colours = page.getByRole("listitem");
  await expect(colours).toHaveCount(8);
  await expect(colours.first()).toContainText("24° and up");
  await expect(colours.first()).toContainText("Lemon");
  await expect(colours.last()).toContainText("below 0°");
  await expect(colours.last()).toContainText("Emperor");
  await expect(colours.filter({ hasText: "Fondant" })).toContainText("2 rows");
});

test("speaks Dutch when asked, and keeps doing so", async ({ page, app }) => {
  await logIn(page, app);
  await page.getByRole("button", { name: "Nederlands" }).click();
  await expect(page.getByRole("heading", { name: "Nog 10 rijen te maken" })).toBeVisible();
  await page.reload();
  await expect(page.getByRole("heading", { name: "Nog 10 rijen te maken" })).toBeVisible();
  await expect(page).toHaveTitle("Temperatuurdeken");
});

test.describe("in a Dutch browser", () => {
  test.use({ locale: "nl-NL" });

  test("starts in Dutch, until English is picked", async ({ page, app }) => {
    await page.goto(app);
    await expect(page.getByRole("button", { name: "Inloggen" })).toBeVisible();
    await page.getByRole("button", { name: "English" }).click();
    await page.reload();
    await expect(page.getByRole("button", { name: "Log in" })).toBeVisible();
  });
});

test("Renata keeps company on every screen and cheers for a row", async ({ page, app }) => {
  await logIn(page, app);
  const renata = page.locator(".renata");
  for (const screen of ["Days", "Blanket", "Colours", "To do"]) {
    await page.getByRole("button", { name: screen }).click();
    await renata.scrollIntoViewIfNeeded();
    await expect(renata.locator("svg")).toBeVisible();
    await expect(renata.locator(".says")).not.toBeEmpty();
  }
  await expect(renata).not.toHaveClass(/happy/);
  await page.getByRole("button", { name: "1 row done" }).click();
  await expect(renata).toHaveClass(/happy/);
});

test("fits a phone without scrolling sideways, and breaks no page rules", async ({ page, app }) => {
  const problems: string[] = [];
  page.on("pageerror", (e) => problems.push(e.message));
  page.on("console", (m) => { if (/content.security.policy/i.test(m.text())) problems.push(m.text()); });
  await logIn(page, app);
  for (const screen of ["To do", "Days", "Blanket", "Colours"]) {
    await page.getByRole("button", { name: screen }).click();
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
  }
  expect(problems).toEqual([]);
});
