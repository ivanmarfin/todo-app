import { expect, test } from "vitest";
import { credentials } from "./credentials";

test("границы длины и сохранение пробелов", () => {
  const password = ` ${"😸".repeat(13)} `;
  const login = "A_1";
  expect(credentials.parse({ login, password })).toEqual({ login, password });
  expect(
    credentials.safeParse({ login: "a".repeat(32), password: "😸".repeat(128) })
      .success,
  ).toBe(true);
  for (const value of ["ab", "x".repeat(33), "cat!", "кот", "name\n"])
    expect(credentials.safeParse({ login: value, password }).success).toBe(
      false,
    );
  for (const n of [14, 129])
    expect(
      credentials.safeParse({ login, password: "😸".repeat(n) }).success,
    ).toBe(false);
});
