import { expect, test } from "@playwright/test";

test("главная страница", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Задачи" })).toBeVisible();
  await expect(page.getByText("Задач пока нет")).toBeVisible();
});
