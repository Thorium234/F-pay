import type { Metadata } from "next";

import FarmersConsole from "@/components/FarmersConsole";

export const metadata: Metadata = {
  title: "Farmers · F-Pay",
};

export default function FarmersPage() {
  return (
    <>
      <div className="page-head">
        <div>
          <h1>Farmers</h1>
          <p className="subtitle">
            Register farmers, review possible duplicates, search the company farmer list, and update or
            deactivate farmer records.
          </p>
        </div>
      </div>
      <FarmersConsole />
    </>
  );
}
