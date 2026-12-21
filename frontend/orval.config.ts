import { defineConfig } from "orval";
export default defineConfig({
  todo: {
    input: "../api/openapi.yaml",
    output: {
      target: "./src/shared/api/generated/todo.ts",
      client: "react-query",
      httpClient: "fetch",
      clean: true,
    },
  },
});
