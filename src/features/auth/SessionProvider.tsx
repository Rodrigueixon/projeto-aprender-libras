"use client";

import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { authApi, usersApi } from "@/services/api";
import {
  clearSession,
  getAccessToken,
  refreshAccessToken,
  setSessionToken,
} from "@/services/auth/session";
import type { MeResponse } from "@/types/api.types";

interface SessionContextValue {
  me: MeResponse | null;
  isLoading: boolean;
  isAuthenticated: boolean;
  authConfigured: boolean;
  error: string | null;
  refreshMe: () => Promise<void>;
  signOut: () => Promise<void>;
}

const SessionContext = createContext<SessionContextValue>({
  me: null,
  isLoading: true,
  isAuthenticated: false,
  authConfigured: true,
  error: null,
  refreshMe: async () => {},
  signOut: async () => {},
});

export function SessionProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const authConfigured = true;
  const [me, setMe] = useState<MeResponse | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const applyAccessibilityClasses = useCallback((user: MeResponse | null) => {
    if (typeof document === "undefined") return;
    const root = document.documentElement;
    root.classList.toggle("high-contrast", Boolean(user?.preferences.high_contrast));
    root.classList.toggle("reduced-motion", Boolean(user?.preferences.reduced_motion));
  }, []);

  const refreshMe = useCallback(async () => {
    try {
      let token = getAccessToken();
      if (!token) {
        token = await refreshAccessToken();
      }
      if (!token) {
        setMe(null);
        applyAccessibilityClasses(null);
        setError(null);
        return;
      }

      setSessionToken(token);
      const profile = await usersApi.getMe();
      setMe(profile);
      applyAccessibilityClasses(profile);
      setError(null);
    } catch (err) {
      setMe(null);
      applyAccessibilityClasses(null);
      setError(err instanceof Error ? err.message : "Erro ao sincronizar sessão.");
    } finally {
      setIsLoading(false);
    }
  }, [applyAccessibilityClasses]);

  useEffect(() => {
    void refreshMe();
  }, [refreshMe]);

  const signOut = useCallback(async () => {
    try {
      await authApi.logout();
    } catch {
      // Ignora erro de rede no logout e limpa sessão local mesmo assim.
    }
    clearSession();
    setMe(null);
    applyAccessibilityClasses(null);
    router.push("/login");
    router.refresh();
  }, [applyAccessibilityClasses, router]);

  return (
    <SessionContext.Provider
      value={{
        me,
        isLoading,
        isAuthenticated: Boolean(me),
        authConfigured,
        error,
        refreshMe,
        signOut,
      }}
    >
      {children}
    </SessionContext.Provider>
  );
}

export function useSession() {
  return useContext(SessionContext);
}
