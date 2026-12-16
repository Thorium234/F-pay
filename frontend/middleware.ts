import { NextResponse, type NextRequest } from "next/server";

const CSRF_COOKIE = "fpay_csrf";

// Issues the double-submit CSRF cookie when a browser does not have one yet.
export function middleware(request: NextRequest) {
  const response = NextResponse.next();
  const existing = request.cookies.get(CSRF_COOKIE)?.value;
  if (!existing) {
    response.cookies.set(CSRF_COOKIE, crypto.randomUUID(), {
      httpOnly: false,
      sameSite: "lax",
      secure: process.env.NODE_ENV === "production",
      path: "/",
      maxAge: 60 * 60 * 24,
    });
  }
  return response;
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"],
};
