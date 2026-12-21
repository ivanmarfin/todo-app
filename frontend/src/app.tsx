import { ListChecks } from "lucide-react";

export function App() {
  return (
    <main className="mx-auto max-w-2xl px-6 py-16">
      <h1 className="flex items-center gap-3 text-3xl font-semibold tracking-tight">
        <ListChecks aria-hidden="true" className="text-teal-700" />
        Задачи
      </h1>
      <p className="mt-8 rounded-xl border border-dashed border-slate-300 py-12 text-center text-slate-600">
        Задач пока нет
      </p>
    </main>
  );
}
