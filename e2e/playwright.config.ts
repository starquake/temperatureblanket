import { defineConfig, devices } from "@playwright/test";

const phone = { viewport: { width: 375, height: 812 } };

export default defineConfig({
  testDir: ".",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  use: { locale: "en-GB", trace: "retain-on-failure" },
  projects: [
    { name: "chrome", use: { ...devices["Desktop Chrome"], ...phone } },
    { name: "firefox", use: { ...devices["Desktop Firefox"], ...phone } },
  ],
});
