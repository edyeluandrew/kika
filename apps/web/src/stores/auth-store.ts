"use client";

import { create } from "zustand";
import type { User } from "@/schemas/auth";
import * as authApi from "@/services/auth-api";
import { ApiError } from "@/services/api-client";

type AuthState = {
  user: User | null;
  status: "idle" | "loading" | "authenticated" | "anonymous";
  error: string | null;
  bootstrap: () => Promise<void>;
  login: (email: string, password: string) => Promise<void>;
  register: (input: {
    email: string;
    password: string;
    displayName: string;
    countryCode?: string;
  }) => Promise<void>;
  logout: () => Promise<void>;
  clearError: () => void;
};

let bootstrapStarted = false;

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  status: "idle",
  error: null,

  clearError: () => set({ error: null }),

  bootstrap: async () => {
    if (bootstrapStarted || get().status === "authenticated") {
      return;
    }
    bootstrapStarted = true;
    set({ status: "loading", error: null });

    try {
      const user = await authApi.fetchMe();
      set({ user, status: "authenticated" });
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        try {
          const user = await authApi.refreshSession();
          set({ user, status: "authenticated" });
          return;
        } catch {
          set({ user: null, status: "anonymous" });
          return;
        }
      }
      // Network/API issues should not trap the UI in a loading loop.
      set({ user: null, status: "anonymous" });
    }
  },

  login: async (email, password) => {
    set({ error: null });
    try {
      const user = await authApi.login({ email, password });
      set({ user, status: "authenticated" });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to sign in";
      set({ status: "anonymous", error: message });
      throw error;
    }
  },

  register: async (input) => {
    set({ error: null });
    try {
      const user = await authApi.register(input);
      set({ user, status: "authenticated" });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to create account";
      set({ status: "anonymous", error: message });
      throw error;
    }
  },

  logout: async () => {
    try {
      await authApi.logout();
    } finally {
      set({ user: null, status: "anonymous", error: null });
    }
  },
}));
