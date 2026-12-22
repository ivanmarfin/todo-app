import { zodResolver } from "@hookform/resolvers/zod";
import { Link, useNavigate } from "@tanstack/react-router";
import { ListChecks } from "lucide-react";
import { useForm } from "react-hook-form";
import { credentials } from "./credentials";
import { login, register } from "./shared/api/generated/todo";

export function AuthForm({ signup }: { signup: boolean }) {
  const navigate = useNavigate();
  const {
    register: field,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm({ resolver: zodResolver(credentials) });
  const submit = handleSubmit(async (values) => {
    const result = await (signup ? register : login)(values);
    if (result.status === 201 || result.status === 200)
      await navigate({ to: "/", replace: true });
    else setError("root", { message: result.data.message });
  });
  return (
    <main className="grid min-h-dvh place-items-center bg-teal-50/60 p-5">
      <section className="w-full max-w-md rounded-3xl border border-teal-900/10 bg-white p-7 shadow-xl shadow-teal-950/5 sm:p-10">
        <div className="flex items-center gap-2 font-semibold text-teal-800">
          <ListChecks aria-hidden="true" />
          Задачи
        </div>
        <h1 className="mt-7 text-3xl font-semibold tracking-tight">
          {signup ? "Регистрация" : "Вход"}
        </h1>
        <p className="mt-2 text-sm text-slate-600">
          {signup
            ? "Выберите псевдоним без личных данных."
            : "Введите свой псевдоним и пароль."}
        </p>
        <form onSubmit={submit} className="mt-7 grid gap-5">
          <div>
            <label htmlFor="login">Логин</label>
            <input
              id="login"
              autoComplete="username"
              {...field("login")}
              aria-describedby="login-hint"
            />
            <p id="login-hint">
              {errors.login?.message ??
                "3–32 символа · латинские буквы, цифры и _"}
            </p>
          </div>
          <div>
            <label htmlFor="password">Пароль</label>
            <input
              id="password"
              type="password"
              autoComplete={signup ? "new-password" : "current-password"}
              {...field("password")}
              aria-describedby="password-hint"
            />
            <p id="password-hint">
              {errors.password?.message ?? "15–128 символов, включая пробелы"}
            </p>
          </div>
          {errors.root && (
            <p role="alert" className="text-sm text-red-700">
              {errors.root.message}
            </p>
          )}
          <button
            disabled={isSubmitting}
            type="submit"
            className="rounded-xl bg-teal-700 p-3 font-semibold text-white hover:bg-teal-800 disabled:opacity-60"
          >
            {signup ? "Создать аккаунт" : "Войти"}
          </button>
        </form>
        <Link
          className="mt-6 block text-center text-sm font-medium text-teal-800 underline-offset-4 hover:underline"
          to={signup ? "/login" : "/register"}
        >
          {signup ? "Уже есть аккаунт? Войти" : "Создать аккаунт"}
        </Link>
      </section>
    </main>
  );
}
