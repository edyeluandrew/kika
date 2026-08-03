"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { AuthForm, Field } from "@/features/auth/AuthForm";
import { AuthShell } from "@/features/auth/AuthShell";
import { loginFormSchema } from "@/schemas/auth";
import { useAuthStore } from "@/stores/auth-store";

export default function LoginPage() {
  const router = useRouter();
  const login = useAuthStore((state) => state.login);
  const error = useAuthStore((state) => state.error);
  const clearError = useAuthStore((state) => state.clearError);
  const [pending, setPending] = useState(false);
  const [localError, setLocalError] = useState<string | null>(null);

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    clearError();
    setLocalError(null);

    const form = new FormData(event.currentTarget);
    const parsed = loginFormSchema.safeParse({
      email: String(form.get("email") ?? ""),
      password: String(form.get("password") ?? ""),
    });

    if (!parsed.success) {
      setLocalError(parsed.error.issues[0]?.message ?? "Invalid form");
      return;
    }

    setPending(true);
    try {
      await login(parsed.data.email, parsed.data.password);
      router.push("/account");
    } catch {
      // store holds message
    } finally {
      setPending(false);
    }
  }

  return (
    <AuthShell
      title="Welcome back"
      subtitle="Sign in to create rooms and watch together."
    >
      <AuthForm
        onSubmit={onSubmit}
        submitLabel="Sign in"
        pending={pending}
        error={localError ?? error}
        footer={
          <p className="pt-2 text-center text-sm text-[color:rgba(247,243,236,0.7)]">
            New here?{" "}
            <Link href="/register" className="text-[var(--amber)] underline-offset-2 hover:underline">
              Create an account
            </Link>
          </p>
        }
      >
        <Field label="Email" name="email" type="email" autoComplete="email" required />
        <Field
          label="Password"
          name="password"
          type="password"
          autoComplete="current-password"
          required
        />
      </AuthForm>
    </AuthShell>
  );
}
