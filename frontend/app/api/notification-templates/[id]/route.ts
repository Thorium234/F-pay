import type { NextRequest } from "next/server";

import { jsonError, proxyToGo, readJsonObject } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function PATCH(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  const body = await readJsonObject(request);
  if (!body) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      body: "Request body must be valid JSON.",
    });
  }
  return proxyToGo(request, `/notification-templates/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body,
  });
}
