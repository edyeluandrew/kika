import { z } from "zod";

export const genreSchema = z.object({
  id: z.string().uuid(),
  slug: z.string(),
  name: z.string(),
});

export const movieSummarySchema = z.object({
  id: z.string().uuid(),
  slug: z.string(),
  title: z.string(),
  overview: z.string().nullable().optional(),
  releaseYear: z.number().nullable().optional(),
  runtimeSeconds: z.number().nullable().optional(),
  posterUrl: z.string().nullable().optional(),
  backdropUrl: z.string().nullable().optional(),
  popularity: z.number(),
  voteAverage: z.number(),
  isPlayable: z.boolean(),
  genres: z.array(genreSchema).optional(),
});

export const movieSourceSchema = z.object({
  id: z.string().uuid(),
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

export const movieDetailSchema = movieSummarySchema.extend({
  originalTitle: z.string().nullable().optional(),
  tmdbId: z.number().nullable().optional(),
  imdbId: z.string().nullable().optional(),
  voteCount: z.number(),
  originalLanguage: z.string().nullable().optional(),
  sources: z.array(movieSourceSchema),
});

export const movieListSchema = z.object({
  items: z.array(movieSummarySchema),
  page: z.number(),
  limit: z.number(),
  total: z.number(),
  totalPages: z.number(),
});

export const genresResponseSchema = z.object({
  genres: z.array(genreSchema),
});

export const movieResponseSchema = z.object({
  movie: movieDetailSchema,
});

export type MovieSummary = z.infer<typeof movieSummarySchema>;
export type MovieDetail = z.infer<typeof movieDetailSchema>;
export type Genre = z.infer<typeof genreSchema>;
