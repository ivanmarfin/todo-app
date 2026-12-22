import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ListChecks } from "lucide-react";
import { logout } from "./shared/api/generated/todo";

export function App() {
  const client = useQueryClient();
  const navigate = useNavigate();
  const signOut = useMutation({
    mutationFn: async () => {
      const result = await logout();
      if (result.status !== 204) throw new Error("Выход не выполнен");
    },
    onSuccess: async () => {
      client.clear();
      await navigate({ to: "/login", replace: true });
    },
  });
  return (
    <main className="mx-auto max-w-2xl px-6 py-16">
      <header className="flex items-center justify-between">
        <h1 className="flex items-center gap-3 text-3xl font-semibold tracking-tight">
          <ListChecks aria-hidden="true" className="text-teal-700" />
          Задачи
        </h1>
        <button
          type="button"
          className="rounded-xl border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:border-teal-700"
          disabled={signOut.isPending}
          onClick={() => signOut.mutate()}
        >
          Выйти
        </button>
      </header>
      {signOut.isError && (
        <p role="alert" className="mt-4 text-red-700">
          Не удалось выйти. Попробуйте ещё раз.
        </p>
      )}
      <p className="mt-8 rounded-xl border border-dashed border-slate-300 py-12 text-center text-slate-600">
        Задач пока нет
      </p>
    </main>
  );
}
