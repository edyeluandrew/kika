"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { RequireAuth } from "@/features/auth/RequireAuth";
import type { Room } from "@/schemas/rooms";
import { closeRoom, getRoom, joinRoom, leaveRoom } from "@/services/rooms-api";

function RoomLobby() {
  const params = useParams<{ code: string }>();
  const router = useRouter();
  const code = (params.code || "").toUpperCase();
  const [room, setRoom] = useState<Room | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);

  const refresh = useCallback(async () => {
    if (!code) return;
    const next = await getRoom(code);
    setRoom(next);
    setError(null);
  }, [code]);

  useEffect(() => {
    if (!code) return;
    void refresh().catch((err: unknown) => {
      setError(err instanceof Error ? err.message : "Unable to load room");
    });
    const timer = window.setInterval(() => {
      void refresh().catch(() => {
        /* keep last good state while polling */
      });
    }, 5000);
    return () => window.clearInterval(timer);
  }, [code, refresh]);

  async function onJoin() {
    setBusy(true);
    setError(null);
    try {
      const next = await joinRoom(code);
      setRoom(next);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to join room");
    } finally {
      setBusy(false);
    }
  }

  async function onLeave() {
    setBusy(true);
    setError(null);
    try {
      await leaveRoom(code);
      router.push("/movies");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to leave room");
      setBusy(false);
    }
  }

  async function onClose() {
    setBusy(true);
    setError(null);
    try {
      const next = await closeRoom(code);
      setRoom(next);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unable to close room");
    } finally {
      setBusy(false);
    }
  }

  async function onCopy() {
    const url = `${window.location.origin}/rooms/${code}`;
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setError("Could not copy link");
    }
  }

  if (error && !room) {
    return (
      <main className="flex min-h-screen flex-col items-center justify-center gap-4 px-6 text-red-200">
        <p>{error}</p>
        <Link href="/movies" className="text-[var(--amber)]">
          Back to movies
        </Link>
      </main>
    );
  }

  if (!room) {
    return (
      <main className="flex min-h-screen items-center justify-center px-6 text-[var(--sand)]">
        Loading room…
      </main>
    );
  }

  const isOpen = room.status === "OPEN";

  return (
    <main className="relative min-h-screen overflow-hidden px-6 py-10 md:px-10">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />
      <div className="relative mx-auto grid w-full max-w-5xl gap-8 md:grid-cols-[220px_1fr]">
        <div>
          <Link href="/movies" className="text-sm text-[var(--amber)]">
            ← Movies
          </Link>
          <div className="mt-6 overflow-hidden rounded-md bg-[color:rgba(7,21,28,0.8)]">
            {room.movie.posterUrl ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={room.movie.posterUrl}
                alt={room.movie.title}
                className="w-full object-cover"
              />
            ) : (
              <div className="flex aspect-[2/3] items-center justify-center p-4 text-center text-[var(--sand)]">
                {room.movie.title}
              </div>
            )}
          </div>
        </div>

        <section className="pt-2 md:pt-8">
          <p className="font-[family-name:var(--font-display)] text-sm tracking-wide text-[var(--teal)]">
            Watch room
          </p>
          <h1 className="mt-2 font-[family-name:var(--font-display)] text-4xl text-[var(--paper)]">
            {room.movie.title}
          </h1>
          <p className="mt-3 text-sm text-[color:rgba(247,243,236,0.7)]">
            Code <span className="font-semibold text-[var(--amber)]">{room.code}</span>
            {" · "}
            {isOpen ? "Open" : "Closed"}
            {" · "}
            {room.memberCount}/{room.maxMembers} here
          </p>
          <p className="mt-4 max-w-2xl text-sm leading-relaxed text-[color:rgba(247,243,236,0.75)]">
            Lobby mode for Phase 5 — share the code, gather friends. Synchronized playback comes
            next.
          </p>

          <div className="mt-6 flex flex-wrap gap-3">
            <button
              type="button"
              onClick={() => void onCopy()}
              className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)]"
            >
              {copied ? "Link copied" : "Copy invite link"}
            </button>
            {!room.you.isMember && isOpen ? (
              <button
                type="button"
                disabled={busy}
                onClick={() => void onJoin()}
                className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)] disabled:opacity-60"
              >
                {busy ? "Joining…" : "Join room"}
              </button>
            ) : null}
            {room.you.isMember ? (
              <button
                type="button"
                disabled={busy}
                onClick={() => void onLeave()}
                className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)] disabled:opacity-60"
              >
                Leave
              </button>
            ) : null}
            {room.you.isHost && isOpen ? (
              <button
                type="button"
                disabled={busy}
                onClick={() => void onClose()}
                className="rounded-md border border-red-300/40 px-5 py-3 text-sm text-red-200 disabled:opacity-60"
              >
                Close room
              </button>
            ) : null}
          </div>

          {error ? <p className="mt-4 text-sm text-red-200">{error}</p> : null}

          <div className="mt-10">
            <h2 className="text-lg text-[var(--sand)]">Who&apos;s here</h2>
            <ul className="mt-4 space-y-2">
              {room.members.map((member) => (
                <li
                  key={member.userId}
                  className="flex items-center justify-between border-b border-[color:rgba(247,243,236,0.08)] py-2 text-sm"
                >
                  <span className="text-[var(--paper)]">{member.displayName}</span>
                  <span className="text-[color:rgba(247,243,236,0.55)]">
                    {member.role === "HOST" ? "Host" : "Member"}
                  </span>
                </li>
              ))}
              {room.members.length === 0 ? (
                <li className="text-sm text-[color:rgba(247,243,236,0.55)]">No one here yet.</li>
              ) : null}
            </ul>
          </div>

          {room.source?.embedUrl ? (
            <div className="mt-10 overflow-hidden rounded-md border border-[color:rgba(247,243,236,0.15)] bg-black">
              <p className="px-3 py-2 text-xs text-[color:rgba(247,243,236,0.55)]">
                Optional in-app preview (not synced yet)
              </p>
              <div className="aspect-video w-full">
                <iframe
                  title={room.source.sourceTitle || room.movie.title}
                  src={room.source.embedUrl}
                  className="h-full w-full"
                  allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
                  allowFullScreen
                />
              </div>
            </div>
          ) : (
            <p className="mt-10 text-sm text-[color:rgba(247,243,236,0.6)]">
              No in-app stream for this title yet — hang out in the lobby and pick where you&apos;ll
              watch together.
            </p>
          )}
        </section>
      </div>
    </main>
  );
}

export default function RoomPage() {
  return (
    <RequireAuth>
      <RoomLobby />
    </RequireAuth>
  );
}
