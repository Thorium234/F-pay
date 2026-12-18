import { NextResponse } from "next/server";
import { callGo } from "@/lib/backend";
import { getSession } from "@/lib/session";

type RouteContext = { params: Promise<{ path: string[] }> };

async function forward(req: Request, segments: string[], method: string, context: RouteContext) {
  const { path } = await context.params;
  const parts = segments.length > 0 ? segments : path;
  const session = await getSession();
  if (!session) return NextResponse.json({ success: false, message: "Not authenticated." }, { status: 401 });
  if (!session.user.companyId) {
    return NextResponse.json({ success: false, message: "No company context." }, { status: 400 });
  }
  if (parts.length === 0 || parts.some((p) => p === "." || p === ".." || p.includes("/"))) {
    return NextResponse.json({ success: false, message: "Invalid operation path." }, { status: 400 });
  }

  const query = new URL(req.url).search;
  const target = `/api/v1/companies/${encodeURIComponent(session.user.companyId)}/${parts
    .map((p) => encodeURIComponent(p))
    .join("/")}${query}`;
  const body = method === "GET" || method === "HEAD" ? undefined : await req.text();
  const headers: Record<string, string> = {};
  if (body) headers["Content-Type"] = "application/json";
  const result = await callGo(target, session, { method, body, headers });
  return NextResponse.json(result, { status: result.success ? 200 : 400 });
}

export function GET(req: Request, context: RouteContext) {
  return forward(req, [], "GET", context);
}

export function POST(req: Request, context: RouteContext) {
  return forward(req, [], "POST", context);
}

export function PATCH(req: Request, context: RouteContext) {
  return forward(req, [], "PATCH", context);
}

export function DELETE(req: Request, context: RouteContext) {
  return forward(req, [], "DELETE", context);
}
