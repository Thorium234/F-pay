import { NextResponse } from "next/server";
import { sessionCookie } from "@/lib/session";

export async function POST() {
  const res = NextResponse.json({ success: true, message: "Logged out." });
  res.cookies.set(sessionCookie.name, "", { ...sessionCookie.options(), maxAge: 0 });
  return res;
}
