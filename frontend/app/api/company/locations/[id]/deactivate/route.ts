import type { NextRequest } from "next/server";

import { proxyToGo } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  return proxyToGo(request, `/company/locations/${encodeURIComponent(id)}/deactivate`, { method: "POST" });
}
