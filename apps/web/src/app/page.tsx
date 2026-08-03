"use client";

import Link from "next/link";
import { useAuthStore } from "@/stores/auth-store";

export default function HomePage() {
  const status = useAuthStore((state) => state.status);
  const user = useAuthStore((state) => state.user);

  return (
    <main className="relative min-h-screen overflow-hidden">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />

      <header className="relative z-10 mx-auto flex w-full max-w-6xl items-center justify-between px-6 pt-6 md:px-10">
        <p className="font-[family-name:var(--font-display)] text-xl text-[var(--paper)]">Kika</p>
        <div className="flex items-center gap-3 text-sm">
          {status === "authenticated" && user ? (
            <>
              <span className="hidden text-[color:rgba(247,243,236,0.7)] sm:inline">
                Hi, {user.displayName}
              </span>
              <Link
                href="/account"
                className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 font-semibold text-[var(--paper)]"
              >
                Account
              </Link>
            </>
          ) : (
            <>
              <Link
                href="/login"
                className="rounded-md px-4 py-2 font-semibold text-[var(--paper)]"
              >
                Sign in
              </Link>
              <Link
                href="/register"
                className="rounded-md bg-[var(--amber)] px-4 py-2 font-semibold text-[var(--ink)]"
              >
                Join
              </Link>
            </>
          )}
        </div>
      </header>

      <section className="relative mx-auto flex min-h-[calc(100vh-5rem)] w-full max-w-6xl flex-col justify-center px-6 py-16 md:px-10">
        <p className="animate-rise font-[family-name:var(--font-display)] text-5xl tracking-tight text-[var(--paper)] md:text-7xl lg:text-8xl">
          Kika
        </p>

        <h1 className="animate-rise-delay mt-6 max-w-3xl font-[family-name:var(--font-display)] text-2xl leading-tight text-[var(--sand)] md:text-4xl">
          Different places. One movie. Together.
        </h1>

        <p className="animate-rise-late mt-5 max-w-xl text-base leading-relaxed text-[color:rgba(247,243,236,0.82)] md:text-lg">
          Discover verified films and watch them with friends across villages,
          cities, and countries — synchronized in real time.
        </p>

        <div className="animate-rise-late mt-10 flex flex-wrap items-center gap-4">
          <Link
            href="/movies"
            className="rounded-md bg-[var(--amber)] px-5 py-3 text-sm font-semibold text-[var(--ink)] transition hover:brightness-105"
          >
            Explore movies
          </Link>
          <Link
            href={status === "authenticated" ? "/account" : "/login"}
            className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-5 py-3 text-sm font-semibold text-[var(--paper)] transition hover:border-[var(--paper)]"
          >
            {status === "authenticated" ? "Account" : "Sign in"}
          </Link>
        </div>

        <div className="animate-rise-late mt-14 h-px w-40 bg-[var(--teal)] sync-line" />

        <p className="animate-rise-late mt-8 max-w-lg text-sm text-[color:rgba(247,243,236,0.65)]">
          Phase 3 catalogue is live. Sync TMDB, browse titles, then watch rooms come next.
        </p>
      </section>
    </main>
  );
}
