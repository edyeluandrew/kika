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

export async function syncCatalogue() {
  return apiRequest(
    "/api/v1/admin/catalogue/sync",
    z.object({
      imported: z.number(),
      updated: z.number(),
      errors: z.number(),
      message: z.string(),
    }),
    { method: "POST" },
  );
}

export type { MovieSummary };
