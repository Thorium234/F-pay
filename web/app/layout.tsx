import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "F-Pay",
  description: "Agricultural payments and farmer management",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <header className="topbar">
          <Link href="/" className="brand">F-Pay</Link>
          <span className="tagline">Farmer payments console</span>
        </header>
        <main className="container">{children}</main>
      </body>
    </html>
  );
}
