import type { NextRequest } from "next/server";

import { proxyToGo } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  const query = new URLSearchParams();
  const sectorId = request.nextUrl.searchParams.get("sector_id");
  if (sectorId) {
    query.set("sector_id", sectorId);
  }
  return proxyToGo(request, "/crops", { query });
}
