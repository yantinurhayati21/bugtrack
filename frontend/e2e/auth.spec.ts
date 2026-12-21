import { expect, test } from "@playwright/test";
import { DEMO, signIn } from "./helpers";

test.describe("Authentication", () => {
  test("redirects to sign in when not logged in", async ({ page }) => {
    await page.goto("/bugs");
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  });

  test("shows an error for a wrong password", async ({ page }) => {
    await page.goto("/login");
    await page.getByLabel("Email").fill(DEMO.email);
    await page.getByLabel("Password").fill("wrong-password");
    await page.getByRole("button", { name: "Sign in" }).click();
    await expect(page.getByRole("alert")).toHaveText("Incorrect email or password");
    await expect(page).toHaveURL(/\/login$/);
  });

  test("demo account button fills the form and signs in", async ({ page }) => {
    await page.goto("/login");
    await page.getByRole("button", { name: "Fill in demo account" }).click();
    await expect(page.getByLabel("Email")).toHaveValue(DEMO.email);
    await page.getByRole("button", { name: "Sign in" }).click();
    await expect(page.getByText("Active bugs")).toBeVisible();
  });

  test("returns to the requested page after sign in, and signs out", async ({ page }) => {
    await page.goto("/projects");
    await page.getByLabel("Email").fill(DEMO.email);
    await page.getByLabel("Password").fill(DEMO.password);
    await page.getByRole("button", { name: "Sign in" }).click();
    await expect(page.getByRole("heading", { name: "Projects" })).toBeVisible();

    await page.getByRole("button", { name: "Sign out" }).click();
    await expect(page).toHaveURL(/\/login$/);
  });

  test("register validates fields", async ({ page }) => {
    await page.goto("/register");
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page.getByText("Name must be at least 2 characters")).toBeVisible();
    await expect(page.getByText("Enter a valid email address")).toBeVisible();
    await expect(page.getByText("Password must be at least 8 characters")).toBeVisible();
  });

  test("register rejects an email that is already used", async ({ page }) => {
    await page.goto("/register");
    await page.getByLabel("Full name").fill("Another Demo");
    await page.getByLabel("Email").fill(DEMO.email);
    await page.getByLabel("Password").fill("password123");
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page.getByText("An account with this email already exists")).toBeVisible();
  });

  test("smoke: dashboard loads after sign in", async ({ page }) => {
    await signIn(page);
    await expect(page.getByText("Bugs by status")).toBeVisible();
  });
});
