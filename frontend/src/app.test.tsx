import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, RouterProvider } from "@tanstack/react-router";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { createAppRouter } from "./router";

const api = vi.hoisted(() => ({
  me: vi.fn(),
  register: vi.fn(),
  login: vi.fn(),
  logout: vi.fn(),
}));
vi.mock("./shared/api/generated/todo", () => api);
const ok = { status: 200, data: { id: "1", login: "tester" } };
const down = { status: 503 };

test("пользовательские маршруты и очистка кэша", async () => {
  api.me.mockResolvedValueOnce({ status: 401 }).mockResolvedValue(ok);
  api.login.mockResolvedValue({
    status: 401,
    data: { message: "Неверный логин или пароль" },
  });
  api.register.mockResolvedValue({ ...ok, status: 201 });
  api.logout.mockResolvedValueOnce(down).mockResolvedValue({ status: 204 });
  const client = new QueryClient();
  const router = createAppRouter(
    client,
    createMemoryHistory({ initialEntries: ["/"] }),
  );
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  expect(await screen.findByRole("heading", { name: "Вход" })).toBeDefined();
  expect(screen.queryByText("Задач пока нет")).toBeNull();
  fireEvent.click(screen.getByRole("button"));
  await screen.findByText(/От 3 до 32/);
  await screen.findByText(/От 15 до 128/);
  fireEvent.change(screen.getByLabelText("Логин"), {
    target: { value: "Wrong" },
  });
  fireEvent.change(screen.getByLabelText("Пароль"), {
    target: { value: " длинный пароль 123 " },
  });
  fireEvent.click(screen.getByRole("button"));
  await screen.findByText("Неверный логин или пароль");
  fireEvent.click(screen.getByRole("link"));
  await screen.findByRole("heading", { name: "Регистрация" });
  fireEvent.change(screen.getByLabelText("Логин"), {
    target: { value: "Tester" },
  });
  fireEvent.change(screen.getByLabelText("Пароль"), {
    target: { value: " длинный пароль 123 " },
  });
  fireEvent.click(screen.getByRole("button"));
  expect(await screen.findByText("Задач пока нет")).toBeDefined();

  api.me.mockResolvedValueOnce(down);
  await router.invalidate();
  await screen.findByText("Не удалось проверить сеанс.");
  fireEvent.click(screen.getByText("Повторить проверку"));
  await screen.findByText("Задач пока нет");

  fireEvent.click(screen.getByText("Выйти"));
  await screen.findByText("Не удалось выйти. Попробуйте ещё раз.");
  expect(client.getQueryData(["session"])).toBeDefined();
  fireEvent.click(screen.getByText("Выйти"));
  await screen.findByRole("heading", { name: "Вход" });
  expect(client.getQueryCache().getAll()).toHaveLength(0);
});
