import { Suspense } from "react";
import { ConceptPage } from "@/components/app/ConceptPage";

async function Concept({ params }: { params: PageProps<"/[locale]/man/[concept]">["params"] }) {
  const { concept } = await params;
  return <ConceptPage name={concept} />;
}

export default function ConceptRoute({ params }: PageProps<"/[locale]/man/[concept]">) {
  return (
    <Suspense fallback={<p className="loading" />}>
      <Concept params={params} />
    </Suspense>
  );
}
