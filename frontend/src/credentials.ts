import { z } from "zod";
export const credentials = z.object({
  login: z
    .string()
    .regex(
      /^[A-Za-z0-9_]{3,32}$/,
      "От 3 до 32 латинских букв, цифр или знаков _",
    ),
  password: z.string().refine((value) => {
    const n = Array.from(value).length;
    return n >= 15 && n <= 128;
  }, "От 15 до 128 символов"),
});
