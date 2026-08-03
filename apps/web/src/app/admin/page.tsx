"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { RequireAuth } from "@/features/auth/RequireAuth";
import {
  addYouTubeChannel,
  attachYouTubeSource,
  ingestYouTubeChannel,
  listPendingSources,
  listYouTubeChannels,
  publishSource,
  rejectSource,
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
  const [movieId, setMovieId] = useState("");
  const [videoId, setVideoId] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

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
          <p className="text-sm text-[color:rgba(247,243,236,0.65)]">
            Set your email in `ADMIN_EMAILS` on the API, then sign out and sign back in.
          </p>
          <Link href="/account" className="text-[var(--amber)]">
            Back to account
          </Link>
        </div>
      </main>
    );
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

  async function onAttach(event: FormEvent) {
    event.preventDefault();
    setMessage(null);
    setError(null);
    try {
      await attachYouTubeSource(movieId, videoId);
      setMovieId("");
      setVideoId("");
      setMessage("Source attached and waiting for review.");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to attach source");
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
              Source review
            </h1>
            <p className="mt-2 text-sm text-[color:rgba(247,243,236,0.7)]">
              Approve YouTube embeds before they become playable in-app.
            </p>
          </div>
          <Link href="/movies" className="text-sm text-[var(--amber)]">
            Browse movies
          </Link>
        </header>

        {message ? <p className="text-sm text-[var(--teal)]">{message}</p> : null}
        {error ? <p className="text-sm text-red-200">{error}</p> : null}
        {loading ? <p className="text-[var(--sand)]">Loading…</p> : null}

        <section className="space-y-4">
          <h2 className="text-lg text-[var(--sand)]">Attach a YouTube video</h2>
          <form onSubmit={onAttach} className="grid gap-3 md:grid-cols-[1fr_1fr_auto]">
            <input
              value={movieId}
              onChange={(event) => setMovieId(event.target.value)}
              placeholder="Movie UUID"
              className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
              required
            />
            <input
              value={videoId}
              onChange={(event) => setVideoId(event.target.value)}
              placeholder="YouTube video ID or URL"
              className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
              required
            />
            <button type="submit" className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)]">
              Attach
            </button>
          </form>
        </section>

        <section className="space-y-4">
          <h2 className="text-lg text-[var(--sand)]">Approved channels</h2>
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
            <button type="submit" className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)]">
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
                      <a href={source.externalUrl || source.embedUrl} className="text-[var(--amber)]" target="_blank" rel="noreferrer">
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
