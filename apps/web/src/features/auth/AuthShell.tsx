import Link from "next/link";
import type { ReactNode } from "react";

export function AuthShell({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle: string;
  children: ReactNode;
}) {
  return (
    <main className="relative min-h-screen overflow-hidden px-6 py-12">
      <div className="hero-grain absolute inset-0" aria-hidden="true" />
      <div className="relative mx-auto flex min-h-[80vh] w-full max-w-md flex-col justify-center">
        <Link
          href="/"
          className="mb-8 font-[family-name:var(--font-display)] text-3xl text-[var(--paper)]"
        >
          Kika
        </Link>
        <h1 className="font-[family-name:var(--font-display)] text-3xl text-[var(--sand)]">
          {title}
        </h1>
        <p className="mt-3 text-sm leading-relaxed text-[color:rgba(247,243,236,0.72)]">
          {subtitle}
        </p>
        <div className="mt-8">{children}</div>
      </div>
    </main>
  );
}
