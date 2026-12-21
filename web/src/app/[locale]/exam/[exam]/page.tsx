import { Suspense } from "react";
import { ExamPage } from "@/components/exam/ExamPage";

async function Content({ params }: { params: PageProps<"/[locale]/exam/[exam]">["params"] }) {
  const { exam } = await params;
  return <ExamPage id={exam} />;
}

export default function Page({ params }: PageProps<"/[locale]/exam/[exam]">) {
  return (
    <Suspense fallback={<div className="lesson" />}>
      <Content params={params} />
    </Suspense>
  );
}
