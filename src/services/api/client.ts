import {
  clearSession,
  getAccessToken,
  refreshAccessToken,
} from "@/services/auth/session";
import type { FieldError, ProblemDetails } from "@/types/api.types";

export class ApiError extends Error {
  public readonly status: number;
  public readonly title: string;
  public readonly detail: string;
  public readonly requestId?: string;
  public readonly fieldErrors?: FieldError[];

  constructor(problem: ProblemDetails) {
    super(problem.detail || problem.title || "Erro na comunicação com a API");
    this.name = "ApiError";
    this.status = problem.status;
    this.title = problem.title;
    this.detail = problem.detail || problem.title;
    this.requestId = problem.request_id;
    this.fieldErrors = problem.errors;
  }
}

export function getApiBaseUrl(): string {
  const base = process.env.NEXT_PUBLIC_API_BASE_URL?.trim();
  if (!base) {
    return "http://localhost:8080";
  }
  return base.replace(/\/+$/, "");
}

interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  query?: Record<string, string | number | undefined | null>;
  auth?: boolean;
  token?: string;
  cache?: RequestCache;
  signal?: AbortSignal;
}

async function resolveBrowserToken(): Promise<string | undefined> {
  if (typeof window === "undefined") {
    return undefined;
  }
  const existing = getAccessToken();
  if (existing) {
    return existing;
  }
  const refreshed = await refreshAccessToken();
  return refreshed ?? undefined;
}

async function refreshBrowserToken(): Promise<string | undefined> {
  if (typeof window === "undefined") {
    return undefined;
  }
  const refreshed = await refreshAccessToken();
  if (!refreshed) {
    clearSession();
    return undefined;
  }
  return refreshed;
}

function buildUrl(
  path: string,
  query?: Record<string, string | number | undefined | null>
): string {
  const url = new URL(`${getApiBaseUrl()}${path.startsWith("/") ? path : `/${path}`}`);
  if (query) {
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined && value !== null && String(value).trim() !== "") {
        url.searchParams.set(key, String(value));
      }
    }
  }
  return url.toString();
}

async function parseError(res: Response): Promise<ApiError> {
  try {
    const data = (await res.json()) as Partial<ProblemDetails>;
    return new ApiError({
      type: data.type || "about:blank",
      title: data.title || `Erro HTTP ${res.status}`,
      status: data.status || res.status,
      detail: data.detail || res.statusText,
      request_id: data.request_id,
      errors: data.errors,
    });
  } catch {
    return new ApiError({
      type: "about:blank",
      title: `Erro HTTP ${res.status}`,
      status: res.status,
      detail: res.statusText || "Não foi possível processar a resposta do servidor.",
    });
  }
}

/**
 * Cliente HTTP centralizado para consumo da REST API v1 em Go.
 * Inclui Bearer JWT automático, tratamento RFC 7807 e renovação única de sessão em 401.
 */
export async function apiRequest<T>(
  path: string,
  options: RequestOptions = {}
): Promise<T> {
  const method = options.method || "GET";
  const url = buildUrl(path, options.query);

  const execute = async (bearerToken?: string): Promise<Response> => {
    const headers: Record<string, string> = {
      Accept: "application/json",
    };
    if (options.body !== undefined) {
      headers["Content-Type"] = "application/json";
    }
    if (bearerToken) {
      headers.Authorization = `Bearer ${bearerToken}`;
    }

    try {
      return await fetch(url, {
        method,
        headers,
        credentials: "include",
        body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
        cache: options.cache ?? "no-store",
        signal: options.signal,
      });
    } catch {
      throw new ApiError({
        type: "https://sinaliza.edu/errors/network",
        title: "Falha de conexão",
        status: 0,
        detail: "Não foi possível conectar ao servidor da API. Verifique sua conexão e tente novamente.",
      });
    }
  };

  let token = options.token;
  if (!token && options.auth !== false) {
    token = await resolveBrowserToken();
  }

  let res = await execute(token);

  // Intercepta 401 tentando renovar a sessão uma única vez no navegador.
  if (res.status === 401 && typeof window !== "undefined" && !options.token && options.auth !== false) {
    const refreshed = await refreshBrowserToken();
    if (refreshed) {
      res = await execute(refreshed);
    } else if (window.location.pathname !== "/login" && window.location.pathname !== "/register") {
      const next = encodeURIComponent(window.location.pathname);
      window.location.assign(`/login?next=${next}`);
    }
  }

  if (!res.ok) {
    throw await parseError(res);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  return (await res.json()) as T;
}
