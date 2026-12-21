// Takes clean, same-size screenshots for the README and the portfolio.
// Needs the API (with fresh demo data) and the dev server running.
// Usage: node scripts/screenshots.mjs   (set PW_CHANNEL=msedge to use the installed Edge)
import { chromium } from "@playwright/test";
import { mkdir } from "node:fs/promises";

const base = process.env.E2E_BASE_URL ?? "http://localhost:5173";
const out = new URL("../../docs/screenshots/", import.meta.url);
await mkdir(out, { recursive: true });

const browser = await chromium.launch({ channel: process.env.PW_CHANNEL || undefined });
const page = await browser.newPage({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 });
const shot = (name) => page.screenshot({ path: new URL(`${name}.png`, out).pathname.replace(/^\/([A-Za-z]:)/, "$1") });

await page.goto(`${base}/login`);
await page.waitForLoadState("networkidle");
await shot("01-login");

await page.getByRole("button", { name: "Fill in demo account" }).click();
await page.getByRole("button", { name: "Sign in" }).click();
await page.getByText("Active bugs").waitFor();
await page.waitForLoadState("networkidle");
await shot("02-dashboard");

await page.goto(`${base}/bugs?sort=severity`);
await page.locator("tbody tr").first().waitFor();
await shot("03-bug-list");

await page.goto(`${base}/bugs/1`);
await page.getByText("History").waitFor();
await page.waitForLoadState("networkidle");
await shot("04-bug-detail");

await page.goto(`${base}/bugs/new`);
await page.getByRole("button", { name: "Submit bug" }).click();
await shot("05-report-validation");

await page.setViewportSize({ width: 390, height: 844 });
await page.goto(`${base}/`);
await page.getByText("Active bugs").waitFor();
await shot("06-mobile-dashboard");

await browser.close();
console.log("Saved screenshots to docs/screenshots");
