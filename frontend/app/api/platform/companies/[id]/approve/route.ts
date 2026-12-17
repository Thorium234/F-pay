import type { NextRequest } from "next/server";

import { proxyToGo, readJsonObject } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  const body = (await readJsonObject(request)) ?? {};
  return proxyToGo(request, `/platform/companies/${encodeURIComponent(id)}/approve`, { method: "POST", body });
}
