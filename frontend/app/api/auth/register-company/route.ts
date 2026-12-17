import type { NextRequest } from "next/server";

import { getGoBaseUrl, goRequest, goResultToResponse, jsonError, misconfigured, readJsonObject, verifyCsrf } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrf(request);
  if (csrfError) {
    return csrfError;
  }
  const base = getGoBaseUrl();
  if (!base) {
    return misconfigured();
  }
  const body = await readJsonObject(request);
  if (!body) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      body: "Request body must be valid JSON.",
    });
  }
  const result = await goRequest(base, "/auth/register-company", { method: "POST", body });
  return goResultToResponse(result);
}
