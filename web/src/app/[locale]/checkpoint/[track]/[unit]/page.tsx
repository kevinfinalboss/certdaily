import { Suspense } from "react";
import { LessonPlayer } from "@/components/lesson/LessonPlayer";

async function Player({ params }: { params: PageProps<"/[locale]/checkpoint/[track]/[unit]">["params"] }) {
  const { track, unit } = await params;
  return <LessonPlayer checkpoint={{ track, unit }} />;
}

export default function CheckpointPage({ params }: PageProps<"/[locale]/checkpoint/[track]/[unit]">) {
  return (
    <Suspense fallback={<div className="lesson" />}>
      <Player params={params} />
    </Suspense>
  );
}
