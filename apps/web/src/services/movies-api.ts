import {
  genresResponseSchema,
  movieListSchema,
  movieResponseSchema,
  type Genre,
  type MovieDetail,
  type MovieSummary,
} from "@/schemas/movies";
import { apiRequest } from "@/services/api-client";
import { z } from "zod";

export type MovieListParams = {
  search?: string;
  genre?: string;
  country?: string;
  playable?: boolean;
  provider?: string;
  sort?: string;
  page?: number;
  limit?: number;
};

function toQuery(params: MovieListParams): string {
  const query = new URLSearchParams();
  if (params.search) query.set("search", params.search);
  if (params.genre) query.set("genre", params.genre);
  if (params.country) query.set("country", params.country);
  if (params.provider) query.set("provider", params.provider);
  if (params.sort) query.set("sort", params.sort);
  if (params.page) query.set("page", String(params.page));
  if (params.limit) query.set("limit", String(params.limit));
  if (params.playable !== undefined) query.set("playable", String(params.playable));
  const encoded = query.toString();
  return encoded ? `?${encoded}` : "";
}

export async function listMovies(params: MovieListParams = {}) {
  return apiRequest(`/api/v1/movies${toQuery(params)}`, movieListSchema);
}

export async function listTrending(limit = 20) {
  return apiRequest(`/api/v1/movies/trending?limit=${limit}`, movieListSchema);
}

export async function searchMovies(q: string, page = 1) {
  return apiRequest(
    `/api/v1/movies/search?q=${encodeURIComponent(q)}&page=${page}`,
    movieListSchema,
  );
}

export async function getMovie(id: string): Promise<MovieDetail> {
  const data = await apiRequest(`/api/v1/movies/${id}`, movieResponseSchema);
  return data.movie;
}

export async function listGenres(): Promise<Genre[]> {
  const data = await apiRequest("/api/v1/genres", genresResponseSchema);
  return data.genres;
}

const youtubeChannelSchema = z.object({
  id: z.string().uuid(),
  youtubeChannelId: z.string(),
  title: z.string(),
  uploadsPlaylistId: z.string().nullable().optional(),
  isApproved: z.boolean(),
  lastIngestedAt: z.string().nullable().optional(),
});

const pendingSourceSchema = z.object({
  id: z.string().uuid(),
  movieId: z.string().uuid().optional(),
  movieTitle: z.string().optional(),
  moviePosterUrl: z.string().nullable().optional(),
  providerCode: z.string(),
  providerName: z.string(),
  providerContentId: z.string(),
  playbackMode: z.string(),
  embedUrl: z.string().nullable().optional(),
  externalUrl: z.string().nullable().optional(),
  embeddingAllowed: z.boolean(),
  synchronizationSupported: z.boolean(),
  verified: z.boolean(),
  verificationStatus: z.string(),
  sourceTitle: z.string().nullable().optional(),
  channelId: z.string().nullable().optional(),
});

export async function listYouTubeChannels() {
  const data = await apiRequest(
    "/api/v1/admin/youtube/channels",
    z.object({ channels: z.array(youtubeChannelSchema) }),
  );
  return data.channels;
}

export async function addYouTubeChannel(channelId: string, title?: string) {
  const data = await apiRequest(
    "/api/v1/admin/youtube/channels",
    z.object({ channel: youtubeChannelSchema }),
    { method: "POST", body: { channelId, title } },
  );
  return data.channel;
}

export async function ingestYouTubeChannel(id: string) {
  return apiRequest(
    `/api/v1/admin/youtube/channels/${id}/ingest`,
    z.object({
      matched: z.number(),
      skipped: z.number(),
      errors: z.number(),
      message: z.string(),
    }),
    { method: "POST" },
  );
}

export async function attachYouTubeSource(movieId: string, youtubeVideoId: string) {
  const data = await apiRequest(
    "/api/v1/admin/sources/attach",
    z.object({ source: pendingSourceSchema }),
    { method: "POST", body: { movieId, youtubeVideoId } },
  );
  return data.source;
}

export async function listPendingSources() {
  return apiRequest(
    "/api/v1/admin/sources/pending",
    z.object({
      items: z.array(pendingSourceSchema),
      total: z.number(),
    }),
  );
}

export async function publishSource(id: string, note?: string) {
  const data = await apiRequest(
    `/api/v1/admin/sources/${id}/publish`,
    z.object({ source: pendingSourceSchema }),
    { method: "POST", body: { note } },
  );
  return data.source;
}

export async function rejectSource(id: string, note?: string) {
  const data = await apiRequest(
    `/api/v1/admin/sources/${id}/reject`,
    z.object({ source: pendingSourceSchema }),
    { method: "POST", body: { note } },
  );
  return data.source;
}

export async function syncCatalogue() {
  return apiRequest(
    "/api/v1/admin/catalogue/sync",
    z.object({
      imported: z.number(),
      updated: z.number(),
      errors: z.number(),
      message: z.string(),
    }),
    { method: "POST", timeoutMs: 300_000 },
  );
}

export async function syncWatchmodeAvailability(region = "US") {
  return apiRequest(
    `/api/v1/admin/catalogue/watchmode-sync?region=${encodeURIComponent(region)}&limit=40`,
    z.object({
      imported: z.number(),
      updated: z.number(),
      errors: z.number(),
      message: z.string(),
    }),
    { method: "POST", timeoutMs: 180_000 },
  );
}

export async function syncTMDBWatchProviders(regions = "UG,KE,TZ,ZA,NG") {
  return apiRequest(
    `/api/v1/admin/catalogue/tmdb-providers-sync?regions=${encodeURIComponent(regions)}&limit=80`,
    z.object({
      imported: z.number(),
      updated: z.number(),
      errors: z.number(),
      message: z.string(),
    }),
    { method: "POST", timeoutMs: 300_000 },
  );
}

export type { MovieSummary };
