import { roomResponseSchema, type Room } from "@/schemas/rooms";
import { apiRequest } from "@/services/api-client";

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
