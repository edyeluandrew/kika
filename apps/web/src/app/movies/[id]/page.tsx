"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { FormEvent, useEffect, useMemo, useState } from "react";
import type { MovieDetail } from "@/schemas/movies";
import { attachYouTubeSource, getMovie, publishSource } from "@/services/movies-api";
import { createRoom } from "@/services/rooms-api";
import { useAuthStore } from "@/stores/auth-store";

export default function MovieDetailPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const authStatus = useAuthStore((state) => state.status);
  const [movie, setMovie] = useState<MovieDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [youtubeUrl, setYoutubeUrl] = useState("");
  const [sourceMessage, setSourceMessage] = useState<string | null>(null);
  const [attaching, setAttaching] = useState(false);
  const [creatingRoom, setCreatingRoom] = useState(false);

  async function reload(id: string) {
    const next = await getMovie(id);
    setMovie(next);
  }

  useEffect(() => {
    if (!params.id) return;
    void reload(params.id).catch((err: unknown) => {
      setError(err instanceof Error ? err.message : "Unable to load movie");
    });
  }, [params.id]);

  const playableSource = useMemo(() => {
    if (!movie) return null;
    return (
      movie.sources.find(
        (source) =>
          source.verificationStatus === "PUBLISHED" &&
          source.playbackMode === "IN_APP" &&
          Boolean(source.embedUrl),
      ) ?? null
    );
  }, [movie]);

  const externalSources = useMemo(() => {
    if (!movie) return [];
    return movie.sources.filter(
      (source) =>
        source.verificationStatus === "PUBLISHED" &&
        source.playbackMode === "EXTERNAL" &&
        Boolean(source.externalUrl),
    );
  }, [movie]);

  async function onAttachYouTube(event: FormEvent) {
    event.preventDefault();
    if (!movie) return;
    setAttaching(true);
    setSourceMessage(null);
    setError(null);
    try {
      const source = await attachYouTubeSource(movie.id, youtubeUrl);
      await publishSource(source.id);
      setYoutubeUrl("");
      setSourceMessage("YouTube source published.");
      await reload(movie.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to add YouTube source");
    } finally {
      setAttaching(false);
    }
  }

  async function onCreateRoom() {
    if (!movie) return;
    if (authStatus !== "authenticated") {
      router.push(`/login?next=/movies/${movie.id}`);
      return;
    }
    setCreatingRoom(true);
    setError(null);
    try {
      const room = await createRoom(movie.id);
      router.push(`/rooms/${room.code}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to create room");
      setCreatingRoom(false);
    }
  }

  if (error && !movie) {
    return (
      <main className="flex min-h-screen items-center justify-center px-6 text-red-200">
        {error}
      </main>
    );
  }

  if (!movie) {
    return (
      <main className="flex min-h-screen items-center justify-center px-6 text-[var(--sand)]">
        Loading movie…
      </main>
    );
  }

  const runtimeMinutes =
    movie.runtimeSeconds && movie.runtimeSeconds > 0
      ? Math.round(movie.runtimeSeconds / 60)
      : null;

  return (
    <main className="relative min-h-screen overflow-hidden">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />
      {movie.backdropUrl ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={movie.backdropUrl}
          alt=""
          className="absolute inset-0 h-[55vh] w-full object-cover opacity-35"
        />
      ) : null}
      <div className="absolute inset-0 bg-gradient-to-b from-[color:rgba(7,21,28,0.2)] via-[color:rgba(7,21,28,0.75)] to-[var(--cinema-deep)]" />

      <div className="relative mx-auto grid w-full max-w-6xl gap-8 px-6 py-10 md:grid-cols-[240px_1fr] md:px-10 md:py-14">
        <div>
          <Link href="/movies" className="text-sm text-[var(--amber)]">
            ← Back to movies
          </Link>
          <div className="mt-6 overflow-hidden rounded-md bg-[color:rgba(7,21,28,0.8)]">
            {movie.posterUrl ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={movie.posterUrl} alt={movie.title} className="w-full object-cover" />
            ) : (
              <div className="flex aspect-[2/3] items-center justify-center p-4 text-center text-[var(--sand)]">
                {movie.title}
              </div>
            )}
          </div>
        </div>

        <section className="pt-8 md:pt-16">
          <p className="font-[family-name:var(--font-display)] text-sm tracking-wide text-[var(--teal)]">
            Kika
          </p>
          <h1 className="mt-2 font-[family-name:var(--font-display)] text-4xl text-[var(--paper)] md:text-5xl">
            {movie.title}
          </h1>
          <p className="mt-3 text-sm text-[color:rgba(247,243,236,0.7)]">
            {[
              movie.releaseYear,
              runtimeMinutes ? `${runtimeMinutes} min` : null,
              movie.voteAverage > 0 ? `★ ${movie.voteAverage.toFixed(1)}` : null,
            ]
              .filter(Boolean)
              .join(" · ")}
          </p>
          {movie.genres && movie.genres.length > 0 ? (
            <p className="mt-2 text-sm text-[var(--sand)]">
              {movie.genres.map((genre) => genre.name).join(" · ")}
            </p>
          ) : null}
          <p className="mt-6 max-w-2xl text-base leading-relaxed text-[color:rgba(247,243,236,0.82)]">
            {movie.overview || "No overview available."}
          </p>

          <div className="mt-8 flex flex-wrap gap-3">
            <button
              type="button"
              disabled={creatingRoom}
              onClick={() => void onCreateRoom()}
              className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)] disabled:opacity-60"
            >
              {creatingRoom ? "Creating room…" : "Create room"}
            </button>
            <span className="rounded-md border border-[color:rgba(247,243,236,0.25)] px-4 py-3 text-sm text-[color:rgba(247,243,236,0.7)]">
              {movie.isPlayable ? "Watch here available" : "Metadata only for now"}
            </span>
            {user?.role === "ADMIN" ? (
              <Link href="/admin" className="px-4 py-3 text-sm text-[var(--amber)]">
                Manage sources
              </Link>
            ) : null}
          </div>
          {error ? <p className="mt-4 text-sm text-red-200">{error}</p> : null}

          {playableSource?.embedUrl ? (
            <div className="mt-10 overflow-hidden rounded-md border border-[color:rgba(247,243,236,0.15)] bg-black">
              <div className="aspect-video w-full">
                <iframe
                  title={playableSource.sourceTitle || movie.title}
                  src={playableSource.embedUrl}
                  className="h-full w-full"
                  allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
                  allowFullScreen
                />
              </div>
            </div>
          ) : null}

          <div className="mt-10">
            <h2 className="text-lg text-[var(--sand)]">Where to watch</h2>
            <p className="mt-1 text-sm text-[color:rgba(247,243,236,0.55)]">
              Streaming availability via TMDB / JustWatch for East Africa (UG, KE, TZ) and nearby.
              Opens outside Kika — not full in-app playback.
            </p>
            {externalSources.length > 0 ? (
              <div className="mt-4 flex flex-wrap gap-2">
                {externalSources.map((source) => (
                  <a
                    key={source.id}
                    href={source.externalUrl || "#"}
                    target="_blank"
                    rel="noreferrer"
                    className="rounded-md border border-[color:rgba(247,243,236,0.25)] px-4 py-2 text-sm text-[var(--paper)] hover:border-[var(--amber)]"
                  >
                    {source.sourceTitle || source.providerName}
                  </a>
                ))}
              </div>
            ) : (
              <p className="mt-2 text-sm text-[color:rgba(247,243,236,0.6)]">
                No streaming links for this title in UG/KE/TZ yet (or still loading on first open).
              </p>
            )}
            <p className="mt-3 text-xs text-[color:rgba(247,243,236,0.45)]">
              Data from JustWatch via TMDB.
            </p>
          </div>

          {user?.role === "ADMIN" ? (
            <details className="mt-8">
              <summary className="cursor-pointer text-sm text-[color:rgba(247,243,236,0.55)]">
                Advanced: attach YouTube embed (usually trailers)
              </summary>
              <form onSubmit={onAttachYouTube} className="mt-3 space-y-3">
                <div className="flex flex-col gap-3 md:flex-row">
                  <input
                    value={youtubeUrl}
                    onChange={(event) => setYoutubeUrl(event.target.value)}
                    placeholder="Paste YouTube URL or video ID"
                    className="flex-1 rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)]"
                    required
                  />
                  <button
                    type="submit"
                    disabled={attaching}
                    className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)] disabled:opacity-60"
                  >
                    {attaching ? "Adding…" : "Add YouTube"}
                  </button>
                </div>
                {sourceMessage ? <p className="text-sm text-[var(--teal)]">{sourceMessage}</p> : null}
                {error ? <p className="text-sm text-red-200">{error}</p> : null}
              </form>
            </details>
          ) : null}
        </section>
      </div>
    </main>
  );
}
