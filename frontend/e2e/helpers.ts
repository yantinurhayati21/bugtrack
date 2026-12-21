import { expect, type Page } from "@playwright/test";

// Public demo account created by the API seed (see backend/internal/seed).
export const DEMO = { email: "demo@bugtrack.dev", password: "demo12345" };

export async function signIn(page: Page, email = DEMO.email, password = DEMO.password) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText(/Good (morning|afternoon|evening|night)/);
}

/** A title that is unique per run, so tests can find their own bug. */
export const uniqueTitle = (prefix: string) => `${prefix} ${Date.now().toString(36)}`;
