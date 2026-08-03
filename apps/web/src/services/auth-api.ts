import {
  authUserResponseSchema,
  loginFormSchema,
  logoutResponseSchema,
  registerFormSchema,
  type LoginFormValues,
  type RegisterFormValues,
  type User,
} from "@/schemas/auth";
import { apiRequest } from "@/services/api-client";

export async function register(values: RegisterFormValues): Promise<User> {
  const payload = registerFormSchema.parse(values);
  const data = await apiRequest("/api/v1/auth/register", authUserResponseSchema, {
    method: "POST",
    body: {
      email: payload.email,
      password: payload.password,
      displayName: payload.displayName,
      countryCode: payload.countryCode || null,
    },
  });
  return data.user;
}

export async function login(values: LoginFormValues): Promise<User> {
  const payload = loginFormSchema.parse(values);
  const data = await apiRequest("/api/v1/auth/login", authUserResponseSchema, {
    method: "POST",
    body: payload,
  });
  return data.user;
}

export async function refreshSession(): Promise<User> {
  const data = await apiRequest("/api/v1/auth/refresh", authUserResponseSchema, {
    method: "POST",
  });
  return data.user;
}

export async function logout(): Promise<void> {
  await apiRequest("/api/v1/auth/logout", logoutResponseSchema, {
    method: "POST",
  });
}

export async function fetchMe(): Promise<User> {
  const data = await apiRequest("/api/v1/auth/me", authUserResponseSchema);
  return data.user;
}
