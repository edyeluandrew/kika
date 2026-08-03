"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { AuthForm, Field } from "@/features/auth/AuthForm";
import { AuthShell } from "@/features/auth/AuthShell";
import { registerFormSchema } from "@/schemas/auth";
import { useAuthStore } from "@/stores/auth-store";

export default function RegisterPage() {
  const router = useRouter();
  const register = useAuthStore((state) => state.register);
  const error = useAuthStore((state) => state.error);
  const clearError = useAuthStore((state) => state.clearError);
  const [pending, setPending] = useState(false);
  const [localError, setLocalError] = useState<string | null>(null);

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    clearError();
    setLocalError(null);

    const form = new FormData(event.currentTarget);
    const parsed = registerFormSchema.safeParse({
      email: String(form.get("email") ?? ""),
      password: String(form.get("password") ?? ""),
      displayName: String(form.get("displayName") ?? ""),
      countryCode: String(form.get("countryCode") ?? ""),
    });

    if (!parsed.success) {
      setLocalError(parsed.error.issues[0]?.message ?? "Invalid form");
      return;
    }

    setPending(true);
    try {
      await register({
        email: parsed.data.email,
        password: parsed.data.password,
        displayName: parsed.data.displayName,
        countryCode: parsed.data.countryCode || undefined,
      });
      router.push("/account");
    } catch {
      // store holds message
    } finally {
      setPending(false);
    }
  }

  return (
    <AuthShell
      title="Join Kika"
      subtitle="Create an account to invite friends and start watching together."
    >
      <AuthForm
        onSubmit={onSubmit}
        submitLabel="Create account"
        pending={pending}
        error={localError ?? error}
        footer={
          <p className="pt-2 text-center text-sm text-[color:rgba(247,243,236,0.7)]">
            Already have an account?{" "}
            <Link href="/login" className="text-[var(--amber)] underline-offset-2 hover:underline">
              Sign in
            </Link>
          </p>
        }
      >
        <Field
          label="Display name"
          name="displayName"
          autoComplete="nickname"
          required
          placeholder="How friends see you"
        />
        <Field label="Email" name="email" type="email" autoComplete="email" required />
        <Field
          label="Password"
          name="password"
          type="password"
          autoComplete="new-password"
          required
          placeholder="At least 8 chars, letter + number"
        />
        <Field
          label="Country code (optional)"
          name="countryCode"
          autoComplete="country"
          placeholder="UG"
        />
      </AuthForm>
    </AuthShell>
  );
}
