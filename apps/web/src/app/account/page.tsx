"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { RequireAuth } from "@/features/auth/RequireAuth";
import { useAuthStore } from "@/stores/auth-store";

function AccountContent() {
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);

  async function onLogout() {
    await logout();
    router.push("/");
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
          Signed in and ready for watch rooms in the next phases.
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
