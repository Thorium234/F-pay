import { NextResponse, type NextRequest } from "next/server";

import {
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
import type { Company, User } from "@/types/api";

export const dynamic = "force-dynamic";

interface LoginData {
  user?: User;
  companies?: Company[];
  is_platform_admin?: boolean;
  access_token?: string;
  refresh_token?: string;
  expires_in?: number;
}

interface SelectData {
  company?: Company;
  access_token?: string;
  refresh_token?: string;
  expires_in?: number;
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
  if (!body) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", {
      body: "Request body must be valid JSON.",
    });
  }
  const email = typeof body.email === "string" ? body.email.trim() : "";
  const password = typeof body.password === "string" ? body.password : "";
  const details: Record<string, string> = {};
  if (!email) {
    details.email = "Email is required.";
  }
  if (!password) {
    details.password = "Password is required.";
  }
  if (Object.keys(details).length > 0) {
    return jsonError(422, "VALIDATION_ERROR", "Validation failed.", details);
  }

  const result = await goRequest(base, "/auth/login", {
    method: "POST",
    body: { email, password },
  });
  if (result.kind === "transport") {
    return goResultToResponse(result);
  }
  if (!result.ok) {
    return NextResponse.json(result.payload, { status: result.status });
  }
  const data = result.payload.data as LoginData | undefined;
  if (
    !data?.user ||
    !Array.isArray(data.companies) ||
    typeof data.is_platform_admin !== "boolean" ||
    !data.access_token ||
    !data.refresh_token ||
    typeof data.expires_in !== "number"
  ) {
    return jsonError(502, "UPSTREAM_INVALID_RESPONSE", "The server returned an invalid response.");
  }
  if (data.companies.length === 0 && !data.is_platform_admin) {
    return jsonError(403, "NO_ACTIVE_COMPANY", "Your account has no active company. Contact your platform administrator.");
  }

  let tokens: GoTokens = {
    access_token: data.access_token,
    refresh_token: data.refresh_token,
    expires_in: data.expires_in,
  };
  let currentCompany: Company | null = null;

  // With one company, select it now so one login gives a ready company session.
  if (data.companies.length === 1) {
    const company = data.companies[0];
    const selectResult = await goRequest(base, "/auth/select-company", {
      method: "POST",
      token: tokens.access_token,
      body: { company_id: company.id, refresh_token: tokens.refresh_token },
    });
    if (selectResult.kind === "transport") {
      return goResultToResponse(selectResult);
    }
    if (!selectResult.ok) {
      return NextResponse.json(selectResult.payload, { status: selectResult.status });
    }
    const selectData = selectResult.payload.data as SelectData | undefined;
    if (
      !selectData?.company ||
      !selectData.access_token ||
      !selectData.refresh_token ||
      typeof selectData.expires_in !== "number"
    ) {
      return jsonError(502, "UPSTREAM_INVALID_RESPONSE", "The server returned an invalid response.");
    }
    tokens = {
      access_token: selectData.access_token,
      refresh_token: selectData.refresh_token,
      expires_in: selectData.expires_in,
    };
    currentCompany = selectData.company;
  }

  const response = NextResponse.json({
    success: true,
    message: "Login successful.",
    data: {
      user: data.user,
      companies: data.companies,
      is_platform_admin: data.is_platform_admin,
      current_company: currentCompany,
    },
  });
  setAuthCookies(response, tokens);
  return response;
}
