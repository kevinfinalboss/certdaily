import { Suspense } from "react";
import { LabRun } from "@/components/lab/LabRun";

async function Run({ params }: { params: PageProps<"/[locale]/lab/[session]">["params"] }) {
  const { session } = await params;
  return <LabRun sessionId={session} />;
}

export default function LabPage({ params }: PageProps<"/[locale]/lab/[session]">) {
  return (
    <Suspense fallback={<div className="lab-shell" />}>
      <Run params={params} />
    </Suspense>
  );
}
