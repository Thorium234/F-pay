import type { NextRequest } from "next/server";

import { jsonError, proxyToGo, readJsonObject } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  const query = new URLSearchParams();
  for (const key of ["page", "limit"]) {
    const value = request.nextUrl.searchParams.get(key);
    if (value) {
      query.set(key, value);
    }
  }
  return proxyToGo(request, "/notification-templates", { query });
}

export async function POST(request: NextRequest) {
  const body = await readJsonObject(request);
  if (!body) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      body: "Request body must be valid JSON.",
    });
  }
  return proxyToGo(request, "/notification-templates", { method: "POST", body });
}
