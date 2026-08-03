"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { RequireAuth } from "@/features/auth/RequireAuth";
import type { MovieSummary } from "@/schemas/movies";
import {
  addYouTubeChannel,
  attachYouTubeSource,
  ingestYouTubeChannel,
  listMovies,
  listPendingSources,
  listYouTubeChannels,
  publishSource,
  rejectSource,
  syncCatalogue,
  syncTMDBWatchProviders,
  syncWatchmodeAvailability,
} from "@/services/movies-api";
import { useAuthStore } from "@/stores/auth-store";

type Channel = Awaited<ReturnType<typeof listYouTubeChannels>>[number];
type Pending = Awaited<ReturnType<typeof listPendingSources>>["items"][number];

function AdminPanel() {
  const user = useAuthStore((state) => state.user);
  const [channels, setChannels] = useState<Channel[]>([]);
  const [pending, setPending] = useState<Pending[]>([]);
  const [channelId, setChannelId] = useState("");
  const [channelTitle, setChannelTitle] = useState("");
  const [movieQuery, setMovieQuery] = useState("");
  const [movieResults, setMovieResults] = useState<MovieSummary[]>([]);
  const [selectedMovie, setSelectedMovie] = useState<MovieSummary | null>(null);
  const [videoId, setVideoId] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [syncing, setSyncing] = useState(false);
  const [syncingWatchmode, setSyncingWatchmode] = useState(false);
  const [syncingProviders, setSyncingProviders] = useState(false);
  const [searching, setSearching] = useState(false);

  async function refresh() {
    setLoading(true);
    setError(null);
    try {
      const [channelRows, pendingRows] = await Promise.all([
        listYouTubeChannels(),
        listPendingSources(),
      ]);
      setChannels(channelRows);
      setPending(pendingRows.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to load admin data");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  if (user?.role !== "ADMIN") {
    return (
      <main className="flex min-h-screen items-center justify-center px-6 text-[var(--sand)]">
        <div className="max-w-md space-y-3 text-center">
          <p>Admin access required.</p>
          <Link href="/account" className="text-[var(--amber)]">
            Back to account
          </Link>
        </div>
      </main>
    );
  }

  async function onSearchMovies(event: FormEvent) {
    event.preventDefault();
    setSearching(true);
    setError(null);
    try {
      const list = await listMovies({ search: movieQuery || undefined, limit: 12, sort: "popular" });
      setMovieResults(list.items);
      if (list.items.length === 0) {
        setMessage("No movies found. Try Sync more movies first.");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Movie search failed");
    } finally {
      setSearching(false);
    }
  }

  async function onAttach(event: FormEvent) {
    event.preventDefault();
    if (!selectedMovie) {
      setError("Pick a movie from search results first.");
      return;
    }
    setMessage(null);
    setError(null);
    try {
      await attachYouTubeSource(selectedMovie.id, videoId);
      setVideoId("");
      setMessage(`YouTube attached to “${selectedMovie.title}” — publish it below.`);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to attach source");
    }
  }

  async function onAddChannel(event: FormEvent) {
    event.preventDefault();
    setMessage(null);
    setError(null);
    try {
      await addYouTubeChannel(channelId, channelTitle || undefined);
      setChannelId("");
      setChannelTitle("");
      setMessage("Channel added.");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to add channel");
    }
  }

  async function onSyncCatalogue() {
    setSyncing(true);
    setMessage(null);
    setError(null);
    try {
      const result = await syncCatalogue();
      setMessage(result.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Catalogue sync failed");
    } finally {
      setSyncing(false);
    }
  }

  async function onSyncWatchmode() {
    setSyncingWatchmode(true);
    setMessage(null);
    setError(null);
    try {
      const result = await syncWatchmodeAvailability("US");
      setMessage(result.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Watchmode sync failed — add WATCHMODE_API_KEY on the API");
    } finally {
      setSyncingWatchmode(false);
    }
  }

  async function onSyncTMDBProviders() {
    setSyncingProviders(true);
    setMessage(null);
    setError(null);
    try {
      const result = await syncTMDBWatchProviders("UG,KE,TZ,ZA,NG");
      setMessage(result.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "TMDB where-to-watch sync failed");
    } finally {
      setSyncingProviders(false);
    }
  }

  return (
    <main className="relative min-h-screen overflow-hidden px-6 py-10 md:px-10">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />
      <div className="relative mx-auto w-full max-w-5xl space-y-10">
        <header className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <Link href="/" className="font-[family-name:var(--font-display)] text-3xl text-[var(--paper)]">
              Kika
            </Link>
            <h1 className="mt-4 font-[family-name:var(--font-display)] text-3xl text-[var(--sand)]">
              Catalogue & sources
            </h1>
            <p className="mt-2 max-w-2xl text-sm text-[color:rgba(247,243,236,0.7)]">
              TMDB fills titles and East Africa where-to-watch links (JustWatch data). Opening a
              movie page also lazy-loads links. Full in-app Hollywood streams need a license later.
            </p>
          </div>
          <div className="flex flex-wrap gap-3">
            <button
              type="button"
              disabled={syncing}
              onClick={() => void onSyncCatalogue()}
              className="rounded-md bg-[var(--amber)] px-4 py-2 text-sm font-semibold text-[var(--ink)] disabled:opacity-60"
            >
              {syncing ? "Filling catalogue…" : "Fill catalogue (TMDB)"}
            </button>
            <button
              type="button"
              disabled={syncingProviders}
              onClick={() => void onSyncTMDBProviders()}
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 text-sm text-[var(--paper)] disabled:opacity-60"
            >
              {syncingProviders ? "Syncing EA watch…" : "Sync where to watch (EA)"}
            </button>
            <button
              type="button"
              disabled={syncingWatchmode}
              onClick={() => void onSyncWatchmode()}
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 text-sm text-[var(--paper)] disabled:opacity-60"
            >
              {syncingWatchmode ? "Syncing Watchmode…" : "Sync Watchmode (optional)"}
            </button>
            <Link href="/movies" className="px-4 py-2 text-sm text-[var(--amber)]">
              Browse movies
            </Link>
          </div>
        </header>

        {message ? <p className="text-sm text-[var(--teal)]">{message}</p> : null}
        {error ? <p className="text-sm text-red-200">{error}</p> : null}
        {loading ? <p className="text-[var(--sand)]">Loading…</p> : null}

        <section className="space-y-4">
          <h2 className="text-lg text-[var(--sand)]">Optional: YouTube (usually trailers)</h2>
          <p className="text-sm text-[color:rgba(247,243,236,0.6)]">
            Prefer Watchmode for authentic streaming destinations. Use YouTube only for official
            free/full uploads when you truly need an in-app embed.
          </p>
          <form onSubmit={onSearchMovies} className="flex flex-col gap-3 md:flex-row">
            <input
              value={movieQuery}
              onChange={(event) => setMovieQuery(event.target.value)}
              placeholder="Search catalogue (e.g. Spider-Man)"
              className="flex-1 rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
            />
            <button
              type="submit"
              disabled={searching}
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)]"
            >
              {searching ? "Searching…" : "Find movie"}
            </button>
          </form>

          {movieResults.length > 0 ? (
            <div className="grid gap-3 sm:grid-cols-2">
              {movieResults.map((movie) => {
                const selected = selectedMovie?.id === movie.id;
                return (
                  <button
                    key={movie.id}
                    type="button"
                    onClick={() => setSelectedMovie(movie)}
                    className={`flex gap-3 rounded-md border p-3 text-left ${
                      selected
                        ? "border-[var(--amber)] bg-[color:rgba(232,168,74,0.12)]"
                        : "border-[color:rgba(247,243,236,0.12)]"
                    }`}
                  >
                    {movie.posterUrl ? (
                      // eslint-disable-next-line @next/next/no-img-element
                      <img src={movie.posterUrl} alt="" className="h-16 w-11 rounded object-cover" />
                    ) : (
                      <div className="h-16 w-11 rounded bg-[color:rgba(247,243,236,0.1)]" />
                    )}
                    <span className="text-sm text-[var(--paper)]">
                      <span className="block font-medium">{movie.title}</span>
                      <span className="text-[color:rgba(247,243,236,0.6)]">
                        {movie.releaseYear || "Year n/a"}
                      </span>
                    </span>
                  </button>
                );
              })}
            </div>
          ) : null}

          <form onSubmit={onAttach} className="grid gap-3 md:grid-cols-[1fr_auto]">
            <input
              value={videoId}
              onChange={(event) => setVideoId(event.target.value)}
              placeholder="YouTube URL or video ID"
              className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
              required
            />
            <button
              type="submit"
              className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)]"
            >
              {selectedMovie ? `Attach to ${selectedMovie.title}` : "Attach YouTube"}
            </button>
          </form>
          {selectedMovie ? (
            <p className="text-sm text-[color:rgba(247,243,236,0.65)]">
              Selected: <span className="text-[var(--paper)]">{selectedMovie.title}</span>
            </p>
          ) : (
            <p className="text-sm text-[color:rgba(247,243,236,0.55)]">
              Search and tap a movie, then paste a YouTube link. No UUIDs needed.
            </p>
          )}
        </section>

        <section className="space-y-4">
          <h2 className="text-lg text-[var(--sand)]">Approved channels (optional)</h2>
          <p className="text-sm text-[color:rgba(247,243,236,0.6)]">
            Needs `YOUTUBE_API_KEY`. Ingest matches channel uploads to catalogue titles for review.
          </p>
          <form onSubmit={onAddChannel} className="grid gap-3 md:grid-cols-[1fr_1fr_auto]">
            <input
              value={channelId}
              onChange={(event) => setChannelId(event.target.value)}
              placeholder="Channel ID or @handle"
              className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
              required
            />
            <input
              value={channelTitle}
              onChange={(event) => setChannelTitle(event.target.value)}
              placeholder="Display title (optional)"
              className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
            />
            <button
              type="submit"
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)]"
            >
              Add channel
            </button>
          </form>
          <ul className="space-y-3">
            {channels.map((channel) => (
              <li
                key={channel.id}
                className="flex flex-wrap items-center justify-between gap-3 border-b border-[color:rgba(247,243,236,0.12)] py-3 text-sm text-[var(--paper)]"
              >
                <div>
                  <p className="font-medium">{channel.title}</p>
                  <p className="text-[color:rgba(247,243,236,0.6)]">{channel.youtubeChannelId}</p>
                </div>
                <button
                  type="button"
                  className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-3 py-2"
                  onClick={() => {
                    void ingestYouTubeChannel(channel.id)
                      .then(async (result) => {
                        setMessage(result.message);
                        await refresh();
                      })
                      .catch((err: unknown) => {
                        setError(err instanceof Error ? err.message : "Ingest failed");
                      });
                  }}
                >
                  Ingest
                </button>
              </li>
            ))}
          </ul>
        </section>

        <section className="space-y-4">
          <h2 className="text-lg text-[var(--sand)]">Pending review ({pending.length})</h2>
          {pending.length === 0 ? (
            <p className="text-sm text-[color:rgba(247,243,236,0.65)]">No sources waiting for review.</p>
          ) : (
            <ul className="space-y-4">
              {pending.map((source) => (
                <li
                  key={source.id}
                  className="flex flex-wrap items-start justify-between gap-4 border border-[color:rgba(247,243,236,0.12)] p-4"
                >
                  <div className="max-w-xl space-y-1 text-sm text-[var(--paper)]">
                    <p className="font-medium">{source.movieTitle || "Untitled movie"}</p>
                    <p className="text-[color:rgba(247,243,236,0.7)]">
                      {source.sourceTitle || source.providerContentId}
                    </p>
                    {source.embedUrl ? (
                      <a
                        href={source.externalUrl || source.embedUrl}
                        className="text-[var(--amber)]"
                        target="_blank"
                        rel="noreferrer"
                      >
                        Open on YouTube
                      </a>
                    ) : null}
                  </div>
                  <div className="flex gap-2">
                    <button
                      type="button"
                      className="rounded-md bg-[var(--amber)] px-4 py-2 text-sm font-semibold text-[var(--ink)]"
                      onClick={() => {
                        void publishSource(source.id)
                          .then(async () => {
                            setMessage("Source published.");
                            await refresh();
                          })
                          .catch((err: unknown) => {
                            setError(err instanceof Error ? err.message : "Publish failed");
                          });
                      }}
                    >
                      Publish
                    </button>
                    <button
                      type="button"
                      className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 text-sm text-[var(--paper)]"
                      onClick={() => {
                        void rejectSource(source.id)
                          .then(async () => {
                            setMessage("Source rejected.");
                            await refresh();
                          })
                          .catch((err: unknown) => {
                            setError(err instanceof Error ? err.message : "Reject failed");
                          });
                      }}
                    >
                      Reject
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </main>
  );
}

export default function AdminPage() {
  return (
    <RequireAuth>
      <AdminPanel />
    </RequireAuth>
  );
}
