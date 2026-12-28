// Every test gets an app of its own: the real binary with an empty database, and
// a stand-in for Open-Meteo that knows the first ten days of 2025.
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { type AddressInfo, createServer as createTcpServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test as base, expect, type Page } from "@playwright/test";

const binary = join(import.meta.dirname, "../build/blanket-race");
// Emperor, 2x Plum, Magenta, 2x Fondant, Shrimp, Clementine, Saffron, Lemon
const temps = [-2, 1, 2, 5, 9, 9, 13, 17, 21, 25];

export const user = { name: "knitter", password: "wool and needles" };

async function freePort(): Promise<number> {
  const server = createTcpServer().listen(0, "127.0.0.1");
  await once(server, "listening");
  const { port } = server.address() as AddressInfo;
  server.close();
  await once(server, "close");
  return port;
}

export const test = base.extend<{ app: string }, { hash: string }>({
  hash: [async ({}, use) => {
    await use(execFileSync(binary, ["hash-password"], { input: `${user.password}\n` }).toString().trim());
  }, { scope: "worker" }],

  app: async ({ hash }, use, info) => {
    const weather = createServer((req, res) => {
      const query = new URL(req.url!, "http://localhost").searchParams;
      const time: string[] = [];
      const mean: (number | null)[] = [];
      for (let d = Date.parse(query.get("start_date")!); d <= Date.parse(query.get("end_date")!); d += 86_400_000) {
        time.push(new Date(d).toISOString().slice(0, 10));
        mean.push(temps[(d - Date.parse("2025-01-01")) / 86_400_000] ?? null);
      }
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify({ daily: { time, temperature_2m_mean: mean } }));
    }).listen(0, "127.0.0.1");
    await once(weather, "listening");

    const data = mkdtempSync(join(tmpdir(), "blanket-e2e-"));
    const address = `127.0.0.1:${await freePort()}`;
    const server = spawn(binary, {
      env: {
        BLANKET_DATA_DIR: data, BLANKET_YEAR: "2025", BLANKET_ADDR: address, BLANKET_COOKIE_SECURE: "false",
        BLANKET_LATITUDE: "52.10", BLANKET_LONGITUDE: "5.18",
        BLANKET_USERNAME: user.name, BLANKET_PASSWORD_HASH: hash,
        BLANKET_WEATHER_URL: `http://127.0.0.1:${(weather.address() as AddressInfo).port}/`,
      },
    });
    let log = "";
    server.stderr.on("data", (chunk) => (log += chunk));
    try {
      await expect(() => expect(log).toContain("temperatures updated")).toPass({ timeout: 10_000 });
      await expect(async () => expect((await fetch(`http://${address}/healthz`)).ok).toBe(true)).toPass({ timeout: 5_000 });
      await use(`http://${address}`);
    } finally {
      if (server.exitCode === null) {
        server.kill();
        await once(server, "exit");
      }
      weather.close();
      // The binary is built with -race: a race it saw fails the test.
      expect.soft(log).not.toContain("DATA RACE");
      if (info.status !== info.expectedStatus) await info.attach("server log", { body: log });
      rmSync(data, { recursive: true, force: true });
    }
  },
});

export async function logIn(page: Page, app: string, password = user.password): Promise<void> {
  await page.goto(app);
  await page.getByLabel("Name").fill(user.name);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Log in" }).click();
}

export { expect };
