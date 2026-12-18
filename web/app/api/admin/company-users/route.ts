import { NextResponse } from "next/server";
import { callGo } from "@/lib/backend";
import { getSession } from "@/lib/session";

export async function POST(req: Request) {
  const session = await getSession();
  if (!session || !session.user.isPlatformAdmin) {
    return NextResponse.json({ success: false, message: "Platform admin access required." }, { status: 403 });
  }
  const body = await req.json().catch(() => null);
  const result = await callGo("/api/v1/admin/company-users", session, {
    method: "POST",
    body: JSON.stringify(body ?? {}),
  });
  return NextResponse.json(result, { status: result.success ? 201 : 400 });
}
