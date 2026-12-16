"use client";

import type { ApiEnvelope } from "@/types/api";

export function getCookie(name: string): string | undefined {
  if (typeof document === "undefined") {
    return undefined;
  }
  const prefix = `${name}=`;
  for (const part of document.cookie.split(";")) {
    const item = part.trim();
    if (item.startsWith(prefix)) {
      return decodeURIComponent(item.slice(prefix.length));
    }
  }
  return undefined;
}

async function ensureCsrfToken(): Promise<string | undefined> {
  let token = getCookie("fpay_csrf");
  if (token) {
    return token;
  }
  try {
    await fetch("/api/auth/csrf", { credentials: "same-origin", cache: "no-store" });
  } catch {
    return undefined;
  }
  token = getCookie("fpay_csrf");
  return token;
}

export interface ApiFetchOptions {
  method?: string;
  body?: unknown;
  signal?: AbortSignal;
}

/** Browser helper for BFF calls. Adds CSRF headers and handles expired sessions. */
export async function apiFetch<T>(
  path: string,
  options: ApiFetchOptions = {},
): Promise<ApiEnvelope<T>> {
  const method = (options.method ?? "GET").toUpperCase();
  const headers: Record<string, string> = { Accept: "application/json" };
  let bodyText: string | undefined;
  if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    bodyText = JSON.stringify(options.body);
  }
  if (method !== "GET" && method !== "HEAD") {
    const csrf = await ensureCsrfToken();
    if (csrf) {
      headers["X-CSRF-Token"] = csrf;
    }
  }

  let response: Response;
  try {
    response = await fetch(path, {
      method,
      headers,
      body: bodyText,
      credentials: "same-origin",
      cache: "no-store",
      signal: options.signal,
    });
  } catch (error) {
    if ((error as { name?: string } | null)?.name === "AbortError") {
      throw error;
    }
    return {
      success: false,
      message: "Cannot reach the server. Check your connection and try again.",
      error: { code: "NETWORK_ERROR" },
    };
  }

  let payload: ApiEnvelope<T> | null = null;
  try {
    payload = (await response.json()) as ApiEnvelope<T>;
  } catch {
    payload = null;
  }

  if (response.status === 401 && path !== "/api/auth/login") {
    window.location.assign("/login");
  }

  if (!payload || typeof payload.success !== "boolean") {
    return {
      success: false,
      message: "The server returned an unexpected response.",
      error: { code: "INVALID_RESPONSE" },
    };
  }
  return payload;
}

/** Formats validation details as a short list for display. */
export function errorLines(message: string | undefined, details?: Record<string, string>): string[] {
  const lines: string[] = [];
  if (message) {
    lines.push(message);
  }
  if (details) {
    for (const [field, text] of Object.entries(details)) {
      const label = field.replace(/_/g, " ");
      const cleaned = text.replace(new RegExp(`^${field.replace(/_/g, " ")} `, "i"), "");
      lines.push(`${label}: ${cleaned}`);
    }
  }
  return lines;
}
