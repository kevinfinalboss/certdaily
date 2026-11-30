import { Suspense } from "react";
import { TrackPage } from "@/components/app/TrackPage";

async function Track({ params }: { params: PageProps<"/[locale]/tracks/[track]">["params"] }) {
  const { track } = await params;
  return <TrackPage name={track} />;
}

export default function TrackRoute({ params }: PageProps<"/[locale]/tracks/[track]">) {
  return (
    <Suspense fallback={<p className="loading" />}>
      <Track params={params} />
    </Suspense>
  );
}
