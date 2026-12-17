import type { NextRequest } from "next/server";

import { proxyToGo } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function POST(
  request: NextRequest,
  context: { params: Promise<{ id: string; accountId: string }> },
) {
  const { id, accountId } = await context.params;
  return proxyToGo(
    request,
    `/farmers/${encodeURIComponent(id)}/bank-accounts/${encodeURIComponent(accountId)}/set-primary`,
    { method: "POST" },
  );
}
