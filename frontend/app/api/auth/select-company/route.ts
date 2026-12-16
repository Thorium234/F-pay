import { NextResponse, type NextRequest } from "next/server";

import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  clearAuthCookies,
  getGoBaseUrl,
  goRequest,
  goResultToResponse,
  jsonError,
  misconfigured,
  readJsonObject,
  setAuthCookies,
  verifyCsrf,
  type GoTokens,
} from "@/lib/bff";
import type { Company } from "@/types/api";

export const dynamic = "force-dynamic";

interface SelectData {
  company?: Company;
  access_token?: string;
  refresh_token?: string;
  expires_in?: number;
}

function parseTokens(data: SelectData | undefined): GoTokens | null {
  if (!data?.access_token || !data.refresh_token || typeof data.expires_in !== "number") {
    return null;
  }
  return {
    access_token: data.access_token,
    refresh_token: data.refresh_token,
    expires_in: data.expires_in,
  };
}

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
  const companyId = body && typeof body.company_id === "string" ? body.company_id.trim() : "";
  if (!companyId) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      company_id: "Company is required.",
    });
  }

  let accessToken = request.cookies.get(ACCESS_COOKIE)?.value;
  let refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  let refreshedTokens: GoTokens | null = null;

  const select = () =>
    goRequest(base, "/auth/select-company", {
      method: "POST",
      token: accessToken,
      body: {
        company_id: companyId,
        ...(refreshToken ? { refresh_token: refreshToken } : {}),
      },
    });

  let result = await select();
  if (result.kind === "response" && result.status === 401 && refreshToken) {
    const refreshResult = await goRequest(base, "/auth/refresh", {
      method: "POST",
      body: { refresh_token: refreshToken },
    });
    const tokens =
      refreshResult.kind === "response" && refreshResult.ok
        ? parseTokens(refreshResult.payload.data as SelectData | undefined)
        : null;
    if (!tokens) {
      const response = jsonError(401, "SESSION_EXPIRED", "Your session has expired. Please sign in again.");
      clearAuthCookies(response);
      return response;
    }
    refreshedTokens = tokens;
    accessToken = tokens.access_token;
    refreshToken = tokens.refresh_token;
    result = await select();
  }

  if (result.kind === "transport") {
    return goResultToResponse(result);
  }
  if (!result.ok) {
    const response = NextResponse.json(result.payload, { status: result.status });
    if (refreshedTokens) {
      setAuthCookies(response, refreshedTokens);
    }
    return response;
  }

  const data = result.payload.data as SelectData | undefined;
  const tokens = parseTokens(data);
  if (!data?.company || !tokens) {
    return jsonError(502, "UPSTREAM_INVALID_RESPONSE", "The server returned an invalid response.");
  }
  const response = NextResponse.json({
    success: true,
    message: "Company selected.",
    data: { company: data.company },
  });
  setAuthCookies(response, tokens);
  return response;
}
