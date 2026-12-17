import type { NextRequest } from "next/server";

import { jsonError, proxyToGo, readJsonObject } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function GET(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  return proxyToGo(request, `/farmers/${encodeURIComponent(id)}/bank-accounts`);
}

export async function POST(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  const body = await readJsonObject(request);
  if (!body) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      body: "Request body must be valid JSON.",
    });
  }
  return proxyToGo(request, `/farmers/${encodeURIComponent(id)}/bank-accounts`, { method: "POST", body });
}
