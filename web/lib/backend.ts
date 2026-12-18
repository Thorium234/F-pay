import type { BffSession } from "./session";

export function goApiBaseUrl(): string {
  const value = process.env.GO_API_BASE_URL;
  if (!value) {
    return "http://localhost:8080";
  }
  return value.replace(/\/$/, "");
}

export type ApiEnvelope<T> = {
  success: boolean;
  message?: string;
  data?: T;
  error?: { code: string; details?: unknown };
  pagination?: unknown;
};

export async function callGo<T>(
  path: string,
  session: BffSession | null,
  init: RequestInit = {},
): Promise<ApiEnvelope<T>> {
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (session?.accessToken) {
    headers.set("Authorization", `Bearer ${session.accessToken}`);
  }
  const res = await fetch(`${goApiBaseUrl()}${path}`, {
    ...init,
    headers,
    cache: "no-store",
  });
  const text = await res.text();
  let body: ApiEnvelope<T>;
  try {
    body = text ? (JSON.parse(text) as ApiEnvelope<T>) : { success: false, error: { code: "EMPTY_RESPONSE" } };
  } catch {
    body = { success: false, error: { code: "INVALID_UPSTREAM_RESPONSE" } };
  }
  if (!res.ok) {
    return {
      success: false,
      message: body.message ?? `Upstream error (${res.status})`,
      error: body.error ?? { code: `HTTP_${res.status}` },
    };
  }
  return body;
}
