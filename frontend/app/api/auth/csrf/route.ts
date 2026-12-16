import { NextResponse, type NextRequest } from "next/server";

import { CSRF_COOKIE } from "@/lib/bff";

export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  const existing = request.cookies.get(CSRF_COOKIE)?.value;
  const token = existing && existing.length >= 16 ? existing : crypto.randomUUID();
  const response = NextResponse.json({ success: true, data: { csrf_token: token } });
  if (token !== existing) {
    response.cookies.set(CSRF_COOKIE, token, {
      httpOnly: false,
      sameSite: "lax",
      secure: process.env.NODE_ENV === "production",
      path: "/",
      maxAge: 60 * 60 * 24,
    });
  }
  return response;
}
