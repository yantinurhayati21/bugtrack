import { expect, test } from "@playwright/test";
import { signIn, uniqueTitle } from "./helpers";

test.beforeEach(async ({ page }) => {
  await signIn(page);
});

test("report form shows validation errors and focuses the first one", async ({ page }) => {
  await page.goto("/bugs/new");
  await page.getByRole("button", { name: "Submit bug" }).click();
  await expect(page.getByText("Title must be at least 5 characters")).toBeVisible();
  await expect(page.getByText("Choose a project", { exact: true })).toBeVisible();
  await expect(page.getByText("Choose how bad the bug is")).toBeVisible();
  await expect(page.getByLabel("Title")).toBeFocused();
});

test("full bug lifecycle: report, triage, resolve, comment, close", async ({ page }) => {
  const title = uniqueTitle("E2E checkout total wrong");

  // Report
  await page.getByRole("link", { name: "Report a bug" }).first().click();
  await page.getByLabel("Title").fill(title);
  await page.getByLabel("Steps to reproduce").fill("1. Add two items\n2. Open the cart");
  await page.getByLabel("Expected result").fill("Total is the sum of both items");
  await page.getByLabel("Actual result").fill("Total only counts the first item");
  await page.getByLabel("Environment").fill("Playwright, Chromium");
  await page.getByLabel("Project").selectOption({ label: "WEB · Web Store" });
  await page.getByLabel("Severity").selectOption("high");
  await page.getByLabel("Priority").selectOption("high");
  await page.getByRole("button", { name: "Submit bug" }).click();

  // Detail page
  await expect(page).toHaveURL(/\/bugs\/\d+$/);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  const workflow = page.locator("text=Workflow").locator("..");
  await expect(workflow.getByText("Open", { exact: true })).toBeVisible();

  // Assign to myself
  await page.getByRole("button", { name: "Assign to me" }).click();
  await expect(page.getByLabel("Assignee")).toHaveValue(/\d+/);

  // The workflow only offers valid next steps: no "Mark resolved" while open.
  await expect(page.getByRole("button", { name: "Mark resolved" })).toHaveCount(0);
  await page.getByRole("button", { name: "Start progress" }).click();
  await expect(workflow.getByText("In progress", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Mark resolved" }).click();
  await expect(workflow.getByText("Resolved", { exact: true })).toBeVisible();

  // Comment
  await page.getByLabel("Add a comment").fill("Retested in Playwright: fixed.");
  await page.getByRole("button", { name: "Comment", exact: true }).click();
  await expect(page.getByText("Retested in Playwright: fixed.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Comments (1)" })).toBeVisible();

  // Close, then check the history recorded every step
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await expect(workflow.getByText("Closed", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Reopen" })).toBeVisible();
  for (const line of [
    "Demo QA reported this bug",
    "Demo QA assigned it to Demo QA",
    "Demo QA changed status from Open to In progress",
    "Demo QA changed status from In progress to Resolved",
    "Demo QA commented",
    "Demo QA changed status from Resolved to Closed",
  ]) {
    await expect(page.getByText(line, { exact: true })).toBeVisible();
  }
});

test("edit a bug's details", async ({ page }) => {
  const title = uniqueTitle("E2E edit me");
  await page.goto("/bugs/new");
  await page.getByLabel("Title").fill(title);
  await page.getByLabel("Project").selectOption({ label: "MOB · Mobile App" });
  await page.getByLabel("Severity").selectOption("low");
  await page.getByRole("button", { name: "Submit bug" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  await page.getByRole("button", { name: "Edit" }).click();
  await page.getByLabel("Title").fill(`${title} (edited)`);
  await page.getByLabel("Environment").fill("Android 15");
  await page.getByRole("button", { name: "Save changes" }).click();

  await expect(page.getByRole("heading", { level: 1 })).toHaveText(`${title} (edited)`);
  await expect(page.getByText("Android 15")).toBeVisible();
  await expect(page.getByText("Demo QA edited the details")).toBeVisible();
});

test("filters and search are kept in the URL", async ({ page }) => {
  await page.goto("/bugs");
  await page.getByLabel("Severity", { exact: true }).selectOption("critical");
  await expect(page).toHaveURL(/severity=critical/);
  const rows = page.locator("tbody tr");
  await expect(rows.first()).toBeVisible();
  for (const badge of await rows.locator("td:nth-child(3)").allInnerTexts()) {
    expect(badge.trim()).toBe("Critical");
  }

  await page.getByLabel("Search bugs").fill("WEB-1");
  await expect(page).toHaveURL(/q=WEB-1/);
  await expect(page.getByRole("link", { name: "Checkout button does nothing when cart has a discounted item" })).toBeVisible();

  // Reload keeps the same filters (shareable link)
  await page.reload();
  await expect(page.getByLabel("Severity", { exact: true })).toHaveValue("critical");

  await page.getByRole("button", { name: /Clear filters/ }).click();
  await expect(page).toHaveURL(/\/bugs$/);
});

test("unknown bug shows a not found page", async ({ page }) => {
  await page.goto("/bugs/999999");
  await expect(page.getByText("Page not found")).toBeVisible();
});

test("create a project with a duplicate key is rejected", async ({ page }) => {
  await page.goto("/projects");
  await page.getByRole("button", { name: "New project" }).click();
  await page.getByLabel("Key").fill("WEB");
  await page.getByLabel("Name").fill("Another web project");
  await page.getByRole("button", { name: "Create project" }).click();
  await expect(page.getByText("This key is already used by another project")).toBeVisible();
});
