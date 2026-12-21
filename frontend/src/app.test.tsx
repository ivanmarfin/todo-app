import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { App } from "./app";

test("показывает пустой список при первом открытии", () => {
  render(<App />);
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Задачи");
  expect(screen.getByText("Задач пока нет")).toBeDefined();
});
