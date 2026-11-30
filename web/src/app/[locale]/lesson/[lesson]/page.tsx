import { Suspense } from "react";
import { LessonPlayer } from "@/components/lesson/LessonPlayer";

async function Player({ params }: { params: PageProps<"/[locale]/lesson/[lesson]">["params"] }) {
  const { lesson } = await params;
  return <LessonPlayer lessonName={lesson} />;
}

export default function LessonPage({ params }: PageProps<"/[locale]/lesson/[lesson]">) {
  return (
    <Suspense fallback={<div className="lesson" />}>
      <Player params={params} />
    </Suspense>
  );
}
