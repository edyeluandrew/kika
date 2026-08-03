"use client";

import type { FormEvent, ReactNode } from "react";

export function AuthForm({
  onSubmit,
  children,
  submitLabel,
  pending,
  error,
  footer,
}: {
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
  children: ReactNode;
  submitLabel: string;
  pending?: boolean;
  error?: string | null;
  footer?: ReactNode;
}) {
  return (
    <form onSubmit={onSubmit} className="space-y-4">
      {children}
      {error ? (
        <p className="rounded-md border border-red-400/40 bg-red-950/40 px-3 py-2 text-sm text-red-100">
          {error}
        </p>
      ) : null}
      <button
        type="submit"
        disabled={pending}
        className="w-full rounded-md bg-[var(--amber)] px-4 py-3 text-sm font-semibold text-[var(--ink)] transition hover:brightness-105 disabled:opacity-60"
      >
        {pending ? "Please wait…" : submitLabel}
      </button>
      {footer}
    </form>
  );
}

export function Field({
  label,
  name,
  type = "text",
  autoComplete,
  required,
  placeholder,
}: {
  label: string;
  name: string;
  type?: string;
  autoComplete?: string;
  required?: boolean;
  placeholder?: string;
}) {
  return (
    <label className="block space-y-2 text-sm text-[var(--sand)]">
      <span>{label}</span>
      <input
        name={name}
        type={type}
        autoComplete={autoComplete}
        required={required}
        placeholder={placeholder}
        className="w-full rounded-md border border-[color:rgba(247,243,236,0.2)] bg-[color:rgba(7,21,28,0.65)] px-3 py-3 text-[var(--paper)] outline-none transition focus:border-[var(--teal)]"
      />
    </label>
  );
}
