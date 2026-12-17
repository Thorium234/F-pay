// Shared helpers for the Next.js BFF. The BFF is the single client-facing
// mediator for the web app, SMS client views/actions and the future React
// Native app; the Go API stays authoritative for all business rules. See
// docs/architecture/0001-bff-single-mediator.md.
import { NextResponse, type NextRequest } from "next/server";

export const ACCESS_COOKIE = "fpay_access";
export const REFRESH_COOKIE = "fpay_refresh";
export const CSRF_COOKIE = "fpay_csrf";

const REFRESH_COOKIE_PATH = "/api";
const GO_TIMEOUT_MS = 10_000;

export interface ApiErrorBody {
  code: string;
  details?: Record<string, string>;
  request_id?: string;
}

export interface ApiEnvelope {
  success: boolean;
  message?: string;
  data?: unknown;
  error?: ApiErrorBody;
}

export interface GoTokens {
  access_token: string;
  refresh_token: string;
  expires_in: number;
}

export type GoResult =
  | { kind: "response"; status: number; ok: boolean; payload: ApiEnvelope }
  | { kind: "transport"; status: number; code: string; message: string };

function secureCookies(): boolean {
  return process.env.NODE_ENV === "production";
}

export function getGoBaseUrl(): string | null {
  const raw = process.env.GO_API_BASE_URL?.trim();
  if (raw) {
    return raw.replace(/\/+$/, "");
  }
  if (process.env.NODE_ENV === "production") {
    return null;
  }
  return "http://localhost:8080/api/v1";
}

export function jsonError(
  status: number,
  code: string,
  message: string,
  details?: Record<string, string>,
): NextResponse {
  const error: ApiErrorBody = { code };
  if (details && Object.keys(details).length > 0) {
    error.details = details;
  }
  return NextResponse.json({ success: false, message, error }, { status });
}

export function misconfigured(): NextResponse {
  return jsonError(500, "SERVER_MISCONFIGURED", "The server is not configured correctly.");
}

export function setAuthCookies(response: NextResponse, tokens: GoTokens): void {
  const secure = secureCookies();
  const maxAge = Math.max(1, Math.floor(tokens.expires_in));
  response.cookies.set(ACCESS_COOKIE, tokens.access_token, {
    httpOnly: true,
    sameSite: "lax",
    secure,
    path: "/",
    maxAge,
  });
  response.cookies.set(REFRESH_COOKIE, tokens.refresh_token, {
    httpOnly: true,
    sameSite: "lax",
    secure,
    path: REFRESH_COOKIE_PATH,
    maxAge: 60 * 60 * 24 * 7,
  });
}

export function clearAuthCookies(response: NextResponse): void {
  const secure = secureCookies();
  response.cookies.set(ACCESS_COOKIE, "", { httpOnly: true, sameSite: "lax", secure, path: "/", maxAge: 0 });
  response.cookies.set(REFRESH_COOKIE, "", {
    httpOnly: true,
    sameSite: "lax",
    secure,
    path: REFRESH_COOKIE_PATH,
    maxAge: 0,
  });
}

/** Validates CSRF for state-changing BFF requests. Returns an error response or null. */
export function verifyCsrf(request: NextRequest): NextResponse | null {
  const method = request.method.toUpperCase();
  if (method === "GET" || method === "HEAD" || method === "OPTIONS") {
    return null;
  }
  const cookie = request.cookies.get(CSRF_COOKIE)?.value;
  const header = request.headers.get("x-csrf-token");
  if (!cookie || !header || cookie !== header) {
    return jsonError(403, "CSRF_FAILED", "Request could not be verified. Reload the page and try again.");
  }
  // Double-submit CSRF cookie + header is the primary check. When the browser
  // sends Origin, also require a same-origin signal. Behind a reverse proxy the
  // Host header can be rewritten, so trust Sec-Fetch-Site or configured origins.
  const origin = request.headers.get("origin");
  if (origin) {
    const candidates = new Set<string>();
    for (const name of ["host", "x-forwarded-host"]) {
      const value = request.headers.get(name);
      if (value) {
        for (const part of value.split(",")) {
          const trimmed = part.trim().toLowerCase();
          if (trimmed) {
            candidates.add(trimmed);
          }
        }
      }
    }
    for (const allowed of (process.env.BFF_ALLOWED_ORIGINS ?? "").split(",")) {
      const trimmed = allowed.trim().toLowerCase();
      if (!trimmed) continue;
      try {
        candidates.add(new URL(trimmed).host.toLowerCase());
      } catch {
        // Ignore malformed configuration entries.
      }
    }
    let originHost = "";
    try {
      originHost = new URL(origin).host.toLowerCase();
    } catch {
      originHost = "";
    }
    const fetchSite = (request.headers.get("sec-fetch-site") ?? "").toLowerCase();
    const sameOriginSignal = fetchSite === "same-origin" || fetchSite === "none";
    if (!originHost || (!candidates.has(originHost) && !sameOriginSignal)) {
      console.warn("csrf origin rejected", {
        originHost,
        fetchSite,
        host: request.headers.get("host"),
        forwardedHost: request.headers.get("x-forwarded-host"),
      });
      return jsonError(403, "CSRF_FAILED", "Request could not be verified. Reload the page and try again.");
    }
  }
  return null;
}

export async function readJsonObject(request: NextRequest): Promise<Record<string, unknown> | null> {
  try {
    const body: unknown = await request.json();
    if (body && typeof body === "object" && !Array.isArray(body)) {
      return body as Record<string, unknown>;
    }
    return null;
  } catch {
    return null;
  }
}

/** Calls the Go API and normalizes transport failures into a stable result. */
export async function goRequest(
  base: string,
  path: string,
  options: { method?: string; body?: unknown; token?: string; query?: URLSearchParams } = {},
): Promise<GoResult> {
  const method = options.method ?? "GET";
  const headers: Record<string, string> = { Accept: "application/json" };
  let bodyText: string | undefined;
  if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    bodyText = JSON.stringify(options.body);
  }
  if (options.token) {
    headers.Authorization = `Bearer ${options.token}`;
  }
  const qs = options.query && options.query.toString() ? `?${options.query.toString()}` : "";
  let upstream: Response;
  try {
    upstream = await fetch(`${base}${path}${qs}`, {
      method,
      headers,
      body: bodyText,
      cache: "no-store",
      redirect: "manual",
      signal: AbortSignal.timeout(GO_TIMEOUT_MS),
    });
  } catch (error) {
    const name = (error as { name?: string } | null)?.name;
    if (name === "TimeoutError" || name === "AbortError") {
      return {
        kind: "transport",
        status: 504,
        code: "UPSTREAM_TIMEOUT",
        message: "The server took too long to respond. Try again.",
      };
    }
    return {
      kind: "transport",
      status: 502,
      code: "UPSTREAM_UNAVAILABLE",
      message: "The server is unavailable. Try again shortly.",
    };
  }
  let payload: unknown;
  try {
    const text = await upstream.text();
    payload = text ? JSON.parse(text) : null;
  } catch {
    return {
      kind: "transport",
      status: 502,
      code: "UPSTREAM_INVALID_RESPONSE",
      message: "The server returned an invalid response.",
    };
  }
  if (!payload || typeof payload !== "object" || typeof (payload as ApiEnvelope).success !== "boolean") {
    return {
      kind: "transport",
      status: 502,
      code: "UPSTREAM_INVALID_RESPONSE",
      message: "The server returned an invalid response.",
    };
  }
  return {
    kind: "response",
    status: upstream.status,
    ok: upstream.ok,
    payload: payload as ApiEnvelope,
  };
}

export function goResultToResponse(result: GoResult): NextResponse {
  if (result.kind === "transport") {
    return jsonError(result.status, result.code, result.message);
  }
  return NextResponse.json(result.payload, { status: result.status });
}

async function attemptRefresh(base: string, refreshToken: string): Promise<GoTokens | null> {
  const result = await goRequest(base, "/auth/refresh", {
    method: "POST",
    body: { refresh_token: refreshToken },
  });
  if (result.kind !== "response" || !result.ok) {
    return null;
  }
  const data = result.payload.data as Partial<GoTokens> | undefined;
  if (!data?.access_token || !data.refresh_token || typeof data.expires_in !== "number") {
    return null;
  }
  return { access_token: data.access_token, refresh_token: data.refresh_token, expires_in: data.expires_in };
}

export interface ProxyOptions {
  method?: string;
  body?: unknown;
  query?: URLSearchParams;
  allowRefresh?: boolean;
}

/**
 * Forwards an authenticated BFF request to the Go API. Tokens stay in HttpOnly
 * cookies; an expired access token is refreshed once and never exposed to the browser.
 */
export async function proxyToGo(
  request: NextRequest,
  path: string,
  options: ProxyOptions = {},
): Promise<NextResponse> {
  const method = (options.method ?? "GET").toUpperCase();
  if (method !== "GET" && method !== "HEAD") {
    const csrfError = verifyCsrf(request);
    if (csrfError) {
      return csrfError;
    }
  }
  const base = getGoBaseUrl();
  if (!base) {
    return misconfigured();
  }

  const accessToken = request.cookies.get(ACCESS_COOKIE)?.value;
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  const allowRefresh = options.allowRefresh !== false;

  let result = await goRequest(base, path, {
    method,
    body: options.body,
    query: options.query,
    token: accessToken,
  });

  let refreshedTokens: GoTokens | null = null;
  if (result.kind === "response" && result.status === 401 && allowRefresh && refreshToken) {
    refreshedTokens = await attemptRefresh(base, refreshToken);
    if (refreshedTokens) {
      result = await goRequest(base, path, {
        method,
        body: options.body,
        query: options.query,
        token: refreshedTokens.access_token,
      });
    }
  }

  if (
    result.kind === "response" &&
    result.status === 401 &&
    allowRefresh &&
    refreshToken &&
    !refreshedTokens
  ) {
    const response = jsonError(401, "SESSION_EXPIRED", "Your session has expired. Please sign in again.");
    clearAuthCookies(response);
    return response;
  }

  const response = goResultToResponse(result);
  if (refreshedTokens) {
    setAuthCookies(response, refreshedTokens);
  }
  return response;
}
