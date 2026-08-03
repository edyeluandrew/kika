import { z } from "zod";

export const roomMovieSchema = z.object({
  id: z.string().uuid(),
  slug: z.string(),
  title: z.string(),
  overview: z.string().nullable().optional(),
  releaseYear: z.number().nullable().optional(),
  posterUrl: z.string().nullable().optional(),
  backdropUrl: z.string().nullable().optional(),
});

export const roomSourceSchema = z.object({
  id: z.string().uuid(),
  providerCode: z.string(),
  providerName: z.string(),
  playbackMode: z.string(),
  embedUrl: z.string().nullable().optional(),
  sourceTitle: z.string().nullable().optional(),
});

export const roomMemberSchema = z.object({
  userId: z.string().uuid(),
  displayName: z.string(),
  role: z.string(),
  joinedAt: z.string(),
});

export const roomYouSchema = z.object({
  userId: z.string().uuid(),
  role: z.string().optional(),
  isMember: z.boolean(),
  isHost: z.boolean(),
});

export const playbackSchema = z.object({
  status: z.enum(["playing", "paused"]).or(z.string()),
  positionMs: z.number(),
  updatedAt: z.string(),
  rate: z.number(),
  version: z.number(),
});

export const roomSchema = z.object({
  id: z.string().uuid(),
  code: z.string(),
  status: z.string(),
  hostUserId: z.string().uuid(),
  maxMembers: z.number(),
  memberCount: z.number(),
  movie: roomMovieSchema,
  source: roomSourceSchema.nullable().optional(),
  members: z.array(roomMemberSchema),
  playback: playbackSchema.optional(),
  createdAt: z.string(),
  closedAt: z.string().nullable().optional(),
  you: roomYouSchema,
});

export const roomResponseSchema = z.object({
  room: roomSchema,
});

export const syncTicketSchema = z.object({
  ticket: z.string(),
  expiresAt: z.string(),
  roomCode: z.string(),
  wsPath: z.string(),
});

export const roomEnvelopeSchema = z.object({
  eventId: z.string(),
  eventType: z.string(),
  roomId: z.string(),
  senderId: z.string().nullable().optional(),
  roomVersion: z.number(),
  serverTimestamp: z.string(),
  payload: z.record(z.unknown()).or(z.unknown()),
});

export type Room = z.infer<typeof roomSchema>;
export type PlaybackState = z.infer<typeof playbackSchema>;
export type RoomEnvelope = z.infer<typeof roomEnvelopeSchema>;
