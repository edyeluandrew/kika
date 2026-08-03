"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { MovieCard } from "@/features/catalogue/MovieCard";
import type { Genre, MovieSummary } from "@/schemas/movies";
import { listGenres, listMovies } from "@/services/movies-api";

const PAGE_SIZE = 20;

export default function MoviesPage() {
  const [movies, setMovies] = useState<MovieSummary[]>([]);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [search, setSearch] = useState("");
  const [genre, setGenre] = useState("");
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function loadFirstPage(nextSearch = search, nextGenre = genre) {
    setLoading(true);
    setError(null);
    try {
      const list = await listMovies({
        search: nextSearch || undefined,
        genre: nextGenre || undefined,
        sort: "popular",
        page: 1,
        limit: PAGE_SIZE,
      });
      setMovies(list.items);
      setPage(list.page);
      setTotal(list.total);
      setTotalPages(list.totalPages);
    } catch (err) {
      setMovies([]);
      setTotal(0);
      setTotalPages(1);
      setError(err instanceof Error ? err.message : "Unable to load movies");
    } finally {
      setLoading(false);
    }
  }

  async function loadMore() {
    if (loadingMore || page >= totalPages) return;
    setLoadingMore(true);
    setError(null);
    try {
      const nextPage = page + 1;
      const list = await listMovies({
        search: search || undefined,
        genre: genre || undefined,
        sort: "popular",
        page: nextPage,
        limit: PAGE_SIZE,
      });
      setMovies((current) => {
        const seen = new Set(current.map((item) => item.id));
        const merged = [...current];
        for (const item of list.items) {
          if (!seen.has(item.id)) merged.push(item);
        }
        return merged;
      });
      setPage(list.page);
      setTotal(list.total);
      setTotalPages(list.totalPages);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to load more movies");
    } finally {
      setLoadingMore(false);
    }
  }

  useEffect(() => {
    void loadFirstPage();
    void listGenres()
      .then(setGenres)
      .catch(() => setGenres([]));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function onSearch(event: FormEvent) {
    event.preventDefault();
    await loadFirstPage(search, genre);
  }

  const hasMore = page < totalPages;

  return (
    <main className="relative min-h-screen overflow-hidden px-6 py-10 md:px-10">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />
      <div className="relative mx-auto w-full max-w-6xl">
        <header className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <Link href="/" className="font-[family-name:var(--font-display)] text-3xl text-[var(--paper)]">
              Kika
            </Link>
            <h1 className="mt-4 font-[family-name:var(--font-display)] text-3xl text-[var(--sand)] md:text-4xl">
              Discover movies
            </h1>
            <p className="mt-2 max-w-xl text-sm text-[color:rgba(247,243,236,0.7)]">
              Browse the catalogue. Playable in-app sources arrive next.
            </p>
          </div>
          <Link href="/account" className="text-sm text-[var(--amber)]">
            Account
          </Link>
        </header>

        <form onSubmit={onSearch} className="mt-8 flex flex-col gap-3 md:flex-row">
          <input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search titles"
            className="flex-1 rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)] outline-none focus:border-[var(--teal)]"
          />
          <select
            value={genre}
            onChange={(event) => setGenre(event.target.value)}
            className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
          >
            <option value="">All genres</option>
            {genres.map((item) => (
              <option key={item.id} value={item.slug}>
                {item.name}
              </option>
            ))}
          </select>
          <button
            type="submit"
            className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)]"
          >
            Search
          </button>
        </form>

        {error ? (
          <div className="mt-4 flex flex-wrap items-center gap-3">
            <p className="text-sm text-red-200">{error}</p>
            <button
              type="button"
              onClick={() => void loadFirstPage()}
              className="text-sm text-[var(--amber)] underline"
            >
              Retry
            </button>
          </div>
        ) : null}

        {!loading && movies.length > 0 ? (
          <p className="mt-6 text-sm text-[color:rgba(247,243,236,0.65)]">
            Showing {movies.length} of {total} movies
          </p>
        ) : null}

        {loading ? (
          <p className="mt-16 text-[var(--sand)]">Loading movies…</p>
        ) : movies.length === 0 ? (
          <div className="mt-16 max-w-lg space-y-3 text-[color:rgba(247,243,236,0.75)]">
            <p>No movies in the catalogue yet.</p>
            <p className="text-sm">
              If the API just woke up, wait a few seconds and retry. Admins can also use Fill
              catalogue (TMDB) on /admin.
            </p>
            <button
              type="button"
              onClick={() => void loadFirstPage()}
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 text-sm text-[var(--paper)]"
            >
              Retry
            </button>
          </div>
        ) : (
          <>
            <div className="mt-6 grid grid-cols-2 gap-5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
              {movies.map((movie) => (
                <MovieCard key={movie.id} movie={movie} />
              ))}
            </div>
            {hasMore ? (
              <div className="mt-10 flex justify-center">
                <button
                  type="button"
                  disabled={loadingMore}
                  onClick={() => void loadMore()}
                  className="rounded-md bg-[var(--amber)] px-6 py-3 text-sm font-semibold text-[var(--ink)] disabled:opacity-60"
                >
                  {loadingMore ? "Loading…" : "Load more"}
                </button>
              </div>
            ) : (
              <p className="mt-10 text-center text-sm text-[color:rgba(247,243,236,0.55)]">
                End of catalogue
              </p>
            )}
          </>
        )}
      </div>
    </main>
  );
}
