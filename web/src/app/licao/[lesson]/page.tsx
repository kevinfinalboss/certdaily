import { Suspense } from "react";
import { LessonPlayer } from "@/components/lesson/LessonPlayer";

async function Player({ params }: { params: PageProps<"/licao/[lesson]">["params"] }) {
  const { lesson } = await params;
  return <LessonPlayer lessonName={lesson} />;
}

export default function LessonPage({ params }: PageProps<"/licao/[lesson]">) {
  return (
    <Suspense fallback={<div className="lesson"><div className="notice">Preparando a lição…</div></div>}>
      <Player params={params} />
    </Suspense>
  );
}
