"use client";

import Link from "next/link";
import { FormEvent, useState } from "react";
import { useRouter } from "next/navigation";
import { RequireAuth } from "@/features/auth/RequireAuth";
import { extractRoomCode } from "@/features/rooms/extractRoomCode";
import { joinRoom } from "@/services/rooms-api";
import { useAuthStore } from "@/stores/auth-store";

function AccountContent() {
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);
  const [joinInput, setJoinInput] = useState("");
  const [joining, setJoining] = useState(false);
  const [joinError, setJoinError] = useState<string | null>(null);

  const parsedCode = extractRoomCode(joinInput);

  async function onLogout() {
    await logout();
    router.push("/");
  }

  async function onJoinRoom(event: FormEvent) {
    event.preventDefault();
    const code = extractRoomCode(joinInput);
    if (!code) {
      setJoinError("Paste the full invite link or a 6-character room code.");
      return;
    }
    setJoining(true);
    setJoinError(null);
    try {
      const room = await joinRoom(code);
      router.push(`/rooms/${room.code}`);
    } catch (err) {
      setJoinError(err instanceof Error ? err.message : "Unable to join room");
      setJoining(false);
    }
  }

  return (
    <main className="relative min-h-screen overflow-hidden px-6 py-12">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />
      <div className="relative mx-auto w-full max-w-2xl">
        <Link
          href="/"
          className="font-[family-name:var(--font-display)] text-3xl text-[var(--paper)]"
        >
          Kika
        </Link>

        <h1 className="mt-10 font-[family-name:var(--font-display)] text-4xl text-[var(--sand)]">
          Your account
        </h1>
        <p className="mt-3 text-[color:rgba(247,243,236,0.72)]">
          Create a room from any movie, or join with a code / invite link.
        </p>

        <dl className="mt-10 space-y-4 text-sm">
          <div>
            <dt className="text-[color:rgba(247,243,236,0.55)]">Name</dt>
            <dd className="mt-1 text-lg text-[var(--paper)]">{user?.displayName}</dd>
          </div>
          <div>
            <dt className="text-[color:rgba(247,243,236,0.55)]">Email</dt>
            <dd className="mt-1 text-lg text-[var(--paper)]">{user?.email}</dd>
          </div>
          <div>
            <dt className="text-[color:rgba(247,243,236,0.55)]">Country</dt>
            <dd className="mt-1 text-lg text-[var(--paper)]">{user?.countryCode || "—"}</dd>
          </div>
          <div>
            <dt className="text-[color:rgba(247,243,236,0.55)]">Role</dt>
            <dd className="mt-1 text-lg text-[var(--paper)]">{user?.role || "USER"}</dd>
          </div>
        </dl>

        <form onSubmit={onJoinRoom} className="mt-10 space-y-3">
          <h2 className="text-lg text-[var(--sand)]">Join a room</h2>
          <p className="text-sm text-[color:rgba(247,243,236,0.55)]">
            Paste the invite link or just the 6-letter code (e.g. VPGBN5).
          </p>
          <div className="flex flex-col gap-3 sm:flex-row">
            <input
              value={joinInput}
              onChange={(event) => setJoinInput(event.target.value)}
              placeholder="https://kika-peach.vercel.app/rooms/… or VPGBN5"
              className="flex-1 rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)] outline-none focus:border-[var(--teal)]"
              autoComplete="off"
              spellCheck={false}
            />
            <button
              type="submit"
              disabled={joining || !parsedCode}
              className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)] disabled:opacity-60"
            >
              {joining ? "Joining…" : "Join"}
            </button>
          </div>
          {parsedCode ? (
            <p className="text-sm text-[var(--teal)]">
              Detected room code: <span className="font-mono tracking-widest">{parsedCode}</span>
            </p>
          ) : null}
          {joinError ? <p className="text-sm text-red-200">{joinError}</p> : null}
        </form>

        <div className="mt-10 flex flex-wrap gap-3">
          {user?.role === "ADMIN" ? (
            <Link
              href="/admin"
              className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)]"
            >
              Source review
            </Link>
          ) : null}
          <button
            type="button"
            onClick={() => void onLogout()}
            className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm font-semibold text-[var(--paper)]"
          >
            Sign out
          </button>
          <Link
            href="/movies"
            className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm font-semibold text-[var(--paper)]"
          >
            Browse movies
          </Link>
        </div>
      </div>
    </main>
  );
}

export default function AccountPage() {
  return (
    <RequireAuth>
      <AccountContent />
    </RequireAuth>
  );
}
