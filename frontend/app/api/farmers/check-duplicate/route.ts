import type { NextRequest } from "next/server";

import { jsonError, proxyToGo, readJsonObject } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest) {
  const body = await readJsonObject(request);
  if (!body) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      body: "Request body must be valid JSON.",
    });
  }
  return proxyToGo(request, "/farmers/check-duplicate", { method: "POST", body });
}
