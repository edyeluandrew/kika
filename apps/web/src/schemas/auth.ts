import { z } from "zod";

export const userSchema = z.object({
  id: z.string().uuid(),
  email: z.string().email(),
  displayName: z.string(),
  role: z.enum(["USER", "ADMIN"]).default("USER"),
  countryCode: z.string().nullable().optional(),
  createdAt: z.string(),
});

export const authUserResponseSchema = z.object({
  user: userSchema,
});

export const logoutResponseSchema = z.object({
  loggedOut: z.boolean(),
});

export const registerFormSchema = z.object({
  email: z.string().email("Enter a valid email"),
  password: z
    .string()
    .min(8, "Password must be at least 8 characters")
    .regex(/[A-Za-z]/, "Password must include a letter")
    .regex(/[0-9]/, "Password must include a number"),
  displayName: z.string().min(2, "Name must be at least 2 characters").max(80),
  countryCode: z
    .string()
    .trim()
    .transform((value) => value.toUpperCase())
    .refine((value) => value === "" || /^[A-Z]{2}$/.test(value), {
      message: "Use a 2-letter country code",
    })
    .optional(),
});

export const loginFormSchema = z.object({
  email: z.string().email("Enter a valid email"),
  password: z.string().min(1, "Password is required"),
});

export type User = z.infer<typeof userSchema>;
export type RegisterFormValues = z.infer<typeof registerFormSchema>;
export type LoginFormValues = z.infer<typeof loginFormSchema>;
