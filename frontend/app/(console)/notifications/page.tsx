import type { Metadata } from "next";

import NotificationsConsole from "@/components/NotificationsConsole";

export const metadata: Metadata = {
  title: "SMS notifications · F-Pay",
};

export default function NotificationsPage() {
  return (
    <>
      <div className="page-head">
        <div>
          <h1>SMS notifications</h1>
          <p className="subtitle">
            Queue test SMS from company templates, follow the provider status, and manage the templates this
            company uses.
          </p>
        </div>
      </div>
      <NotificationsConsole />
    </>
  );
}
