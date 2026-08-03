import {
  roomResponseSchema,
  syncTicketSchema,
  type Room,
} from "@/schemas/rooms";
import { apiRequest } from "@/services/api-client";
import { getWebEnv } from "@/schemas/env";

export async function createRoom(movieId: string): Promise<Room> {
  const data = await apiRequest("/api/v1/rooms", roomResponseSchema, {
    method: "POST",
    body: { movieId },
  });
  return data.room;
}

export async function getRoom(code: string): Promise<Room> {
  const data = await apiRequest(
    `/api/v1/rooms/${encodeURIComponent(code)}`,
    roomResponseSchema,
  );
  return data.room;
}

export async function joinRoom(code: string): Promise<Room> {
  const data = await apiRequest(
    `/api/v1/rooms/${encodeURIComponent(code)}/join`,
    roomResponseSchema,
    { method: "POST" },
  );
  return data.room;
}

export async function leaveRoom(code: string): Promise<Room> {
  const data = await apiRequest(
    `/api/v1/rooms/${encodeURIComponent(code)}/leave`,
    roomResponseSchema,
    { method: "POST" },
  );
  return data.room;
}

export async function closeRoom(code: string): Promise<Room> {
  const data = await apiRequest(
    `/api/v1/rooms/${encodeURIComponent(code)}/close`,
    roomResponseSchema,
    { method: "POST" },
  );
  return data.room;
}

export async function controlPlayback(
  code: string,
  action: "play" | "pause" | "seek" | "sync",
  positionMs: number,
): Promise<Room> {
  const data = await apiRequest(
    `/api/v1/rooms/${encodeURIComponent(code)}/playback`,
    roomResponseSchema,
    { method: "POST", body: { action, positionMs } },
  );
  return data.room;
}

export async function fetchSyncTicket(code: string) {
  return apiRequest(
    `/api/v1/rooms/${encodeURIComponent(code)}/sync-ticket`,
    syncTicketSchema,
    { method: "POST" },
  );
}

/** WebSocket base for live sync — connect to the API host, not the Next proxy. */
export function getWsBaseUrl(): string {
  const { NEXT_PUBLIC_WS_BASE_URL, NEXT_PUBLIC_API_BASE_URL } = getWebEnv();
  if (NEXT_PUBLIC_WS_BASE_URL) {
    return NEXT_PUBLIC_WS_BASE_URL.replace(/\/$/, "");
  }
  if (NEXT_PUBLIC_API_BASE_URL.startsWith("http")) {
    return NEXT_PUBLIC_API_BASE_URL.replace(/^http/, "ws").replace(/\/$/, "");
  }
  if (typeof window !== "undefined") {
    const host = window.location.hostname;
    if (host.includes("vercel.app") || host.includes("kika")) {
      return "wss://kika-api.onrender.com";
    }
    return `ws://${host}:8080`;
  }
  return "ws://localhost:8080";
}
