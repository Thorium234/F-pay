import Link from "next/link";
import { getSession } from "@/lib/session";

export default async function Home() {
  const session = await getSession();
  return (
    <div className="card">
      <h1>F-Pay</h1>
      <p>Multi-company agricultural payments and farmer management.</p>
      {session ? (
        <>
          <p className="ok">Signed in as {session.user.fullName} ({session.user.email}).</p>
          <nav>
            {session.user.isPlatformAdmin && <Link href="/admin">Platform admin</Link>}
            {session.user.companyId && <Link href="/farmers">Farmers</Link>}
            {session.user.companyId && <Link href="/operations">Operations</Link>}
            <Link href="/login">Switch account</Link>
          </nav>
        </>
      ) : (
        <nav>
          <Link href="/login">Sign in</Link>
        </nav>
      )}
    </div>
  );
}
