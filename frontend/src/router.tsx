import type { QueryClient } from "@tanstack/react-query";
import {
  createRootRoute,
  createRoute,
  createRouter,
  type RouterHistory,
  redirect,
  useRouter,
} from "@tanstack/react-router";
import { App } from "./app";
import { AuthForm } from "./auth-form";
import { me } from "./shared/api/generated/todo";

function RetrySession() {
  const router = useRouter();
  return (
    <main className="mx-auto max-w-md px-6 py-20">
      <p role="alert">Не удалось проверить сеанс.</p>
      <button
        type="button"
        className="mt-4 rounded-xl bg-teal-700 px-4 py-3 text-white"
        onClick={() => router.invalidate()}
      >
        Повторить проверку
      </button>
    </main>
  );
}

export function createAppRouter(client: QueryClient, history?: RouterHistory) {
  const root = createRootRoute();
  const getParentRoute = () => root;
  const home = createRoute({
    getParentRoute,
    path: "/",
    component: App,
    errorComponent: RetrySession,
    beforeLoad: async () => {
      const session = await client.fetchQuery({
        queryKey: ["session"],
        queryFn: () => me(),
        retry: false,
        staleTime: 0,
      });
      if (session.status === 401) {
        client.clear();
        throw redirect({ to: "/login", replace: true });
      }
      if (session.status !== 200) throw new Error("Сеанс не подтверждён");
    },
  });
  return createRouter({
    history,
    routeTree: root.addChildren([
      home,
      createRoute({
        getParentRoute,
        path: "/register",
        component: () => <AuthForm signup />,
      }),
      createRoute({
        getParentRoute,
        path: "/login",
        component: () => <AuthForm signup={false} />,
      }),
    ]),
  });
}
