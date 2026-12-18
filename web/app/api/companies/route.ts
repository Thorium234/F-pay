import { NextResponse } from "next/server";
import { callGo } from "@/lib/backend";
import { getSession } from "@/lib/session";

export async function GET() {
  const session = await getSession();
  if (!session) {
    return NextResponse.json({ success: false, message: "Not authenticated." }, { status: 401 });
  }
  const path = session.user.isPlatformAdmin
    ? "/api/v1/admin/companies"
    : session.user.companyId
      ? `/api/v1/companies/${encodeURIComponent(session.user.companyId)}`
      : "/api/v1/admin/companies";
  const result = await callGo(path, session);
  return NextResponse.json(result, { status: result.success ? 200 : 403 });
}
