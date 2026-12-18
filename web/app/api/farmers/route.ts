import { NextResponse } from "next/server";
import { callGo } from "@/lib/backend";
import { getSession } from "@/lib/session";

function companyPath(sessionCompanyId: string | null, requested: string | null): string | null {
  // BFF does not decide authorization. It uses the authenticated session's company
  // unless a platform admin explicitly requests a company (Go will verify access).
  if (requested) {
    return `/api/v1/companies/${encodeURIComponent(requested)}/farmers`;
  }
  if (!sessionCompanyId) return null;
  return `/api/v1/companies/${encodeURIComponent(sessionCompanyId)}/farmers`;
}

export async function GET(req: Request) {
  const session = await getSession();
  if (!session) return NextResponse.json({ success: false, message: "Not authenticated." }, { status: 401 });
  const requested = new URL(req.url).searchParams.get("company_id");
  const path = companyPath(session.user.companyId, requested);
  if (!path) return NextResponse.json({ success: false, message: "No company context." }, { status: 400 });
  const result = await callGo(path, session);
  return NextResponse.json(result, { status: result.success ? 200 : 403 });
}

export async function POST(req: Request) {
  const session = await getSession();
  if (!session) return NextResponse.json({ success: false, message: "Not authenticated." }, { status: 401 });
  const requested = new URL(req.url).searchParams.get("company_id");
  const path = companyPath(session.user.companyId, requested);
  if (!path) return NextResponse.json({ success: false, message: "No company context." }, { status: 400 });
  const body = await req.json().catch(() => null);
  const result = await callGo(path, session, { method: "POST", body: JSON.stringify(body ?? {}) });
  return NextResponse.json(result, { status: result.success ? 201 : 400 });
}
