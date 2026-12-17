import { NextResponse, type NextRequest } from "next/server";

const CSRF_COOKIE = "fpay_csrf";
const SESSION_COOKIES = ["fpay_access", "fpay_refresh"];
const PUBLIC_PAGES = ["/login", "/register"];
const PROTECTED_PREFIXES = ["/farmers", "/company", "/deliveries", "/notifications", "/platform"];

function hasSession(request: NextRequest): boolean {
  return SESSION_COOKIES.some((name) => Boolean(request.cookies.get(name)?.value));
}

// Keeps browser traffic on the BFF: console pages need a session cookie and
// signed-in users leave the login/register pages. The Go API still enforces
// real authentication, tenant scope and role permissions on every request.
export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const session = hasSession(request);
  const isPublicPage = PUBLIC_PAGES.some((path) => pathname === path);
  const isProtectedPage =
    pathname === "/" || PROTECTED_PREFIXES.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`));

  if (isPublicPage && session) {
    const url = request.nextUrl.clone();
    url.pathname = "/";
    url.search = "";
    return NextResponse.redirect(url);
  }
  if (isProtectedPage && !session) {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    url.search = "";
    return NextResponse.redirect(url);
  }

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
