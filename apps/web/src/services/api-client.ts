import { apiResponseSchema, healthDataSchema, type HealthData } from "@/schemas/api";
import { getWebEnv } from "@/schemas/env";
import type { z } from "zod";

export class ApiError extends Error {
  code: string;
  status: number;

  constructor(message: string, code: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.status = status;
  }
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  signal?: AbortSignal;
  timeoutMs?: number;
};

async function apiRequestOnce<T extends z.ZodTypeAny>(
  path: string,
  dataSchema: T,
  options: RequestOptions = {},
): Promise<z.infer<T>> {
  const { NEXT_PUBLIC_API_BASE_URL } = getWebEnv();
  const controller = new AbortController();
  const timeoutMs = options.timeoutMs ?? 45_000;
  const timeout = setTimeout(() => controller.abort(), timeoutMs);
  const signal = options.signal ?? controller.signal;

  try {
    const response = await fetch(`${NEXT_PUBLIC_API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers: {
        Accept: "application/json",
        ...(options.body !== undefined ? { "Content-Type": "application/json" } : {}),
      },
      body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
      credentials: "include",
      cache: "no-store",
      signal,
    });

    const json: unknown = await response.json();
    const parsed = apiResponseSchema(dataSchema).safeParse(json);

    if (!parsed.success) {
      throw new ApiError("Unexpected API response shape", "INTERNAL_ERROR", response.status);
    }

    if (!parsed.data.success || parsed.data.data == null) {
      throw new ApiError(
        parsed.data.error?.message ?? "API request failed",
        parsed.data.error?.code ?? "INTERNAL_ERROR",
        response.status,
      );
    }

    return parsed.data.data;
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    throw new ApiError("Unable to reach the Kika API", "NETWORK_ERROR", 0);
  } finally {
    clearTimeout(timeout);
  }
}

export async function apiRequest<T extends z.ZodTypeAny>(
  path: string,
  dataSchema: T,
  options: RequestOptions = {},
): Promise<z.infer<T>> {
  try {
    return await apiRequestOnce(path, dataSchema, options);
  } catch (error) {
    // Render free tier cold starts can miss the first attempt.
    if (error instanceof ApiError && error.code === "NETWORK_ERROR") {
      return apiRequestOnce(path, dataSchema, { ...options, timeoutMs: options.timeoutMs ?? 60_000 });
    }
    throw error;
  }
}

export function fetchHealth(): Promise<HealthData> {
  return apiRequest("/health", healthDataSchema);
}

export function fetchReady(): Promise<HealthData> {
  return apiRequest("/ready", healthDataSchema);
}
