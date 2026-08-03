"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { MovieCard } from "@/features/catalogue/MovieCard";
import type { Genre, MovieSummary } from "@/schemas/movies";
import { listGenres, listMovies, syncCatalogue } from "@/services/movies-api";
import { useAuthStore } from "@/stores/auth-store";

export default function MoviesPage() {
  const status = useAuthStore((state) => state.status);
  const [movies, setMovies] = useState<MovieSummary[]>([]);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [search, setSearch] = useState("");
  const [genre, setGenre] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [syncMessage, setSyncMessage] = useState<string | null>(null);
  const [syncing, setSyncing] = useState(false);

  async function load(nextSearch = search, nextGenre = genre) {
    setLoading(true);
    setError(null);
    try {
      const [list, genreRows] = await Promise.all([
        listMovies({
          search: nextSearch || undefined,
          genre: nextGenre || undefined,
          sort: "popular",
          limit: 24,
        }),
        listGenres(),
      ]);
      setMovies(list.items);
      setGenres(genreRows);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to load movies");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function onSearch(event: FormEvent) {
    event.preventDefault();
    await load(search, genre);
  }

  async function onSync() {
    setSyncing(true);
    setSyncMessage(null);
    setError(null);
    try {
      const result = await syncCatalogue();
      setSyncMessage(result.message);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Sync failed");
    } finally {
      setSyncing(false);
    }
  }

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
              Browse TMDB catalogue metadata. Playable in-app sources arrive in Phase 4.
            </p>
          </div>
          {status === "authenticated" ? (
            <button
              type="button"
              onClick={() => void onSync()}
              disabled={syncing}
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 text-sm font-semibold text-[var(--paper)] disabled:opacity-60"
            >
              {syncing ? "Syncing…" : "Sync TMDB"}
            </button>
          ) : (
            <Link href="/login" className="text-sm text-[var(--amber)]">
              Sign in to sync catalogue
            </Link>
          )}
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

        {syncMessage ? (
          <p className="mt-4 text-sm text-[var(--teal)]">{syncMessage}</p>
        ) : null}
        {error ? <p className="mt-4 text-sm text-red-200">{error}</p> : null}

        {loading ? (
          <p className="mt-16 text-[var(--sand)]">Loading movies…</p>
        ) : movies.length === 0 ? (
          <div className="mt-16 max-w-lg space-y-3 text-[color:rgba(247,243,236,0.75)]">
            <p>No movies in the catalogue yet.</p>
            <p className="text-sm">
              Add your `TMDB_API_KEY` to `services/api/.env`, restart the API, sign in, then click
              <span className="text-[var(--amber)]"> Sync TMDB</span>.
            </p>
          </div>
        ) : (
          <div className="mt-10 grid grid-cols-2 gap-5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {movies.map((movie) => (
              <MovieCard key={movie.id} movie={movie} />
            ))}
          </div>
        )}
      </div>
    </main>
  );
}
