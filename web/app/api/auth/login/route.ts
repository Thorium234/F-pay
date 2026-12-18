import { NextResponse } from "next/server";
import { callGo } from "@/lib/backend";
import { encodeSession, sessionCookie, type BffSession } from "@/lib/session";

type GoLoginData = {
  access_token: string;
  expires_at: string;
  user: {
    id: string;
    full_name: string;
    email: string;
    is_platform_admin: boolean;
    role: string;
    company_id: string | null;
  };
  memberships?: Array<{ company_id: string; company_name: string; company_status: string; role: string }>;
  company_id?: string;
};

export async function POST(req: Request) {
  const body = await req.json().catch(() => null);
  if (!body || typeof body.email !== "string" || typeof body.password !== "string") {
    return NextResponse.json({ success: false, message: "Email and password required." }, { status: 400 });
  }

  const result = await callGo<GoLoginData>("/api/v1/auth/login", null, {
    method: "POST",
    body: JSON.stringify({
      email: body.email,
      password: body.password,
      ...(typeof body.company_id === "string" && body.company_id ? { company_id: body.company_id } : {}),
    }),
  });

  if (!result.success || !result.data) {
    return NextResponse.json(result, { status: 401 });
  }

  // If multiple memberships are returned but no token was issued, the Go API returns
  // COMPANY_SELECTION_REQUIRED; surface it to the browser.
  const session: BffSession = {
    accessToken: result.data.access_token,
    expiresAt: result.data.expires_at,
    user: {
      id: result.data.user.id,
      email: result.data.user.email,
      fullName: result.data.user.full_name,
      role: result.data.user.role,
      isPlatformAdmin: result.data.user.is_platform_admin,
      companyId: result.data.user.company_id ?? null,
    },
  };

  const res = NextResponse.json({
    success: true,
    message: "Login successful.",
    user: session.user,
    memberships: result.data.memberships ?? [],
  });
  res.cookies.set(sessionCookie.name, encodeSession(session), sessionCookie.options());
  return res;
}
