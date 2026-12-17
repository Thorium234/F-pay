import type { NextRequest } from "next/server";

import { proxyToGo } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  const query = new URLSearchParams();
  for (const key of ["status", "q", "page", "limit"]) {
    const value = request.nextUrl.searchParams.get(key);
    if (value) {
      query.set(key, value);
    }
  }
  return proxyToGo(request, "/platform/companies", { query });
}
