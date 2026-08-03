"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { RequireAuth } from "@/features/auth/RequireAuth";
import { SyncedPlayback } from "@/features/rooms/SyncedPlayback";
import { useRoomSocket } from "@/features/rooms/useRoomSocket";
import type { PlaybackState, Room } from "@/schemas/rooms";
import {
  closeRoom,
  controlPlayback,
  getRoom,
  joinRoom,
  leaveRoom,
} from "@/services/rooms-api";

const defaultPlayback: PlaybackState = {
  status: "paused",
  positionMs: 0,
  updatedAt: new Date().toISOString(),
  rate: 1,
  version: 0,
};

function RoomLobby() {
  const params = useParams<{ code: string }>();
  const router = useRouter();
  const code = (params.code || "").toUpperCase();
  const [room, setRoom] = useState<Room | null>(null);
  const [playback, setPlayback] = useState<PlaybackState>(defaultPlayback);
  const [error, setError] = useState<string | null>(null);
  const [syncNote, setSyncNote] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState<"link" | "code" | null>(null);
  const [playbackBusy, setPlaybackBusy] = useState(false);

  const refresh = useCallback(async () => {
    if (!code) return;
    const next = await getRoom(code);
    setRoom(next);
    if (next.playback) {
      setPlayback(next.playback);
    }
    setError(null);
  }, [code]);

  useEffect(() => {
    if (!code) return;
    void refresh().catch((err: unknown) => {
      setError(err instanceof Error ? err.message : "Unable to load room");
    });
    const timer = window.setInterval(() => {
      void refresh().catch(() => {
        /* keep last good state */
      });
    }, 15000);
    return () => window.clearInterval(timer);
  }, [code, refresh]);

  useRoomSocket(code, Boolean(room?.you.isMember && room.status === "OPEN"), {
    onPlayback: (state) => {
      setPlayback(state);
      setSyncNote(null);
    },
    onMembersChanged: () => {
      void refresh().catch(() => undefined);
    },
    onClosed: () => {
      void refresh().catch(() => undefined);
    },
    onError: (message) => setSyncNote(message),
  });

  async function onJoin() {
    setBusy(true);
    setError(null);
    try {
      const next = await joinRoom(code);
      setRoom(next);
      if (next.playback) setPlayback(next.playback);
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

  function inviteUrl() {
    // Prefer live production URL so pasted invites always open for friends.
    return `https://kika-peach.vercel.app/rooms/${code}`;
  }

  async function copyText(text: string): Promise<boolean> {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(text);
        return true;
      }
    } catch {
      // fall through to textarea fallback
    }
    try {
      const area = document.createElement("textarea");
      area.value = text;
      area.setAttribute("readonly", "");
      area.style.position = "fixed";
      area.style.left = "-9999px";
      document.body.appendChild(area);
      area.select();
      const ok = document.execCommand("copy");
      document.body.removeChild(area);
      return ok;
    } catch {
      return false;
    }
  }

  async function onCopyLink() {
    const url = inviteUrl();
    const ok = await copyText(url);
    if (ok) {
      setCopied("link");
      window.setTimeout(() => setCopied(null), 2500);
      setError(null);
    } else {
      setError("Could not copy — select the link below and copy manually.");
    }
  }

  async function onCopyCode() {
    const ok = await copyText(code);
    if (ok) {
      setCopied("code");
      window.setTimeout(() => setCopied(null), 2500);
      setError(null);
    } else {
      setError("Could not copy code — select it and copy manually.");
    }
  }

  async function onHostAction(action: "play" | "pause" | "seek" | "sync", positionMs: number) {
    setPlaybackBusy(true);
    setSyncNote(null);
    try {
      const next = await controlPlayback(code, action, positionMs);
      setRoom(next);
      if (next.playback) setPlayback(next.playback);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Playback control failed");
    } finally {
      setPlaybackBusy(false);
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
            Share the code, join the lobby, and let the host drive playback. Everyone else stays in
            sync.
          </p>

          <div className="mt-6 space-y-3">
            <div className="rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-4 py-3">
              <p className="text-xs uppercase tracking-wide text-[color:rgba(247,243,236,0.55)]">
                Invite link
              </p>
              <p className="mt-1 break-all font-mono text-sm text-[var(--paper)] select-all">
                {`https://kika-peach.vercel.app/rooms/${room.code}`}
              </p>
              <p className="mt-3 text-xs uppercase tracking-wide text-[color:rgba(247,243,236,0.55)]">
                Or room code
              </p>
              <p className="mt-1 font-mono text-2xl tracking-[0.35em] text-[var(--amber)] select-all">
                {room.code}
              </p>
            </div>
            <div className="flex flex-wrap gap-3">
            <button
              type="button"
              onClick={() => void onCopyLink()}
              className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)]"
            >
              {copied === "link" ? "Link copied" : "Copy invite link"}
            </button>
            <button
              type="button"
              onClick={() => void onCopyCode()}
              className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm text-[var(--paper)]"
            >
              {copied === "code" ? "Code copied" : "Copy code only"}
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
          </div>

          {error ? <p className="mt-4 text-sm text-red-200">{error}</p> : null}
          {syncNote ? <p className="mt-2 text-sm text-[var(--sand)]">{syncNote}</p> : null}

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

          {room.you.isMember && isOpen ? (
            <SyncedPlayback
              embedUrl={room.source?.embedUrl}
              isHost={room.you.isHost}
              playback={playback}
              onHostAction={(action, positionMs) => {
                void onHostAction(action, positionMs);
              }}
              busy={playbackBusy}
            />
          ) : null}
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
