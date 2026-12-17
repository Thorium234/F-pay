import type { Metadata } from "next";

import OperationsConsole from "@/components/OperationsConsole";

export const metadata: Metadata = {
  title: "Company setup · F-Pay",
};

export default function CompanySetupPage() {
  return (
    <>
      <div className="page-head">
        <div>
          <h1>Company setup</h1>
          <p className="subtitle">
            Manage your company locations, enable agricultural sectors and configure the crops your company
            receives.
          </p>
        </div>
      </div>
      <OperationsConsole />
    </>
  );
}
