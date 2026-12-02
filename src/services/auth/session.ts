"use client";

const LOGGED_IN_COOKIE = "sinaliza_logged_in";

let inMemoryAccessToken: string | null = null;
let inflightRefresh: Promise<string | null> | null = null;

function getApiBaseUrl(): string {
  const base = process.env.NEXT_PUBLIC_API_BASE_URL?.trim();
  if (!base) {
    return "http://localhost:8080";
  }
  return base.replace(/\/+$/, "");
}

function setLoggedInCookie(active: boolean): void {
  if (typeof document === "undefined") return;
  if (active) {
    document.cookie = `${LOGGED_IN_COOKIE}=1; Path=/; Max-Age=604800; SameSite=Lax`;
  } else {
    document.cookie = `${LOGGED_IN_COOKIE}=; Path=/; Max-Age=0; SameSite=Lax`;
  }
}

export function getAccessToken(): string | null {
  return inMemoryAccessToken;
}

export function setSessionToken(token: string | null): void {
  inMemoryAccessToken = token;
  setLoggedInCookie(Boolean(token));
}

export function clearSession(): void {
  inMemoryAccessToken = null;
  setLoggedInCookie(false);
}

/**
 * Solicita novo access token ao backend Go usando o cookie HttpOnly `sinaliza_refresh_token`.
 * Deduplica chamadas concorrentes para preservar a rotação segura de refresh tokens.
 */
export async function refreshAccessToken(): Promise<string | null> {
  if (typeof window === "undefined") {
    return null;
  }

  if (inflightRefresh) {
    return inflightRefresh;
  }

  inflightRefresh = (async () => {
    try {
      const res = await fetch(`${getApiBaseUrl()}/api/v1/auth/refresh`, {
        method: "POST",
        credentials: "include",
        headers: {
          Accept: "application/json",
        },
        cache: "no-store",
      });

      if (!res.ok) {
        clearSession();
        return null;
      }

      const data = (await res.json()) as { access_token?: string };
      if (!data.access_token) {
        clearSession();
        return null;
      }

      setSessionToken(data.access_token);
      return data.access_token;
    } catch {
      return null;
    } finally {
      inflightRefresh = null;
    }
  })();

  return inflightRefresh;
}
