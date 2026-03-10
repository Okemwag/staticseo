import { Suspense } from "react";

import ResetPasswordClient from "./reset-password-client";

function ResetPasswordFallback() {
  return (
    <div className="min-h-screen bg-[#0B1220] micro-grid flex items-center justify-center px-6 py-12">
      <div className="text-[#9FB0D0]">Loading...</div>
    </div>
  );
}

export default function ResetPasswordPage() {
  return (
    <Suspense fallback={<ResetPasswordFallback />}>
      <ResetPasswordClient />
    </Suspense>
  );
}
