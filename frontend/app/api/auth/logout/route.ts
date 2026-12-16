import { NextResponse, type NextRequest } from "next/server";

import {
  REFRESH_COOKIE,
  clearAuthCookies,
  getGoBaseUrl,
  goRequest,
  verifyCsrf,
} from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrf(request);
  if (csrfError) {
    return csrfError;
  }
  const base = getGoBaseUrl();
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  if (base && refreshToken) {
    const result = await goRequest(base, "/auth/logout", {
      method: "POST",
      body: { refresh_token: refreshToken },
    });
    if (result.kind !== "response" || !result.ok) {
      // Local cookies are still cleared; log the failed server-side revocation.
      console.error(
        "logout: upstream refresh token revocation failed",
        result.kind === "transport" ? result.code : result.status,
      );
    }
  }
  const response = NextResponse.json({ success: true, message: "Logged out.", data: null });
  clearAuthCookies(response);
  return response;
}
