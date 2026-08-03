import { z } from "zod";

const envSchema = z.object({
  // Absolute API URL (local) or same-origin proxy prefix (e.g. /kika-api on Vercel).
  NEXT_PUBLIC_API_BASE_URL: z.string().min(1).default("http://localhost:8080"),
  // Direct WebSocket origin for room sync (e.g. wss://kika-api.onrender.com).
  NEXT_PUBLIC_WS_BASE_URL: z.string().optional().default(""),
});

export type WebEnv = z.infer<typeof envSchema>;

export function getWebEnv(): WebEnv {
  return envSchema.parse({
    NEXT_PUBLIC_API_BASE_URL:
      process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080",
    NEXT_PUBLIC_WS_BASE_URL: process.env.NEXT_PUBLIC_WS_BASE_URL ?? "",
  });
}
