import type { Metadata } from "next";

import PlatformConsole from "@/components/PlatformConsole";

export const metadata: Metadata = {
  title: "Platform approval · F-Pay",
};

export default function PlatformPage() {
  return (
    <>
      <div className="page-head">
        <div>
          <h1>Platform approval</h1>
          <p className="subtitle">
            Approve or reject registered companies. Approved company administrators sign in with the same
            login form as everyone else.
          </p>
        </div>
      </div>
      <PlatformConsole />
    </>
  );
}
