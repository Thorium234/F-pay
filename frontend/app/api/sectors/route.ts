import type { NextRequest } from "next/server";

import { proxyToGo } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  return proxyToGo(request, "/sectors");
}
