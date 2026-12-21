"use client";

import { useState } from "react";
import type { Exam } from "@/lib/api";
import { useApi, useLoad } from "@/lib/useApi";
import { useI18n } from "@/i18n/I18nProvider";
import { ExamPlayer } from "./ExamPlayer";
import { ExamReport } from "./ExamReport";

/** A practice exam: the player while it is open, the report once it is over. */
export function ExamPage({ id }: { id: string }) {
  const { t } = useI18n();
  const api = useApi();
  const loaded = useLoad(() => api.exam(id), api);
  const [finished, setFinished] = useState<Exam | null>(null);
  const exam = finished ?? loaded.data;

  if (!exam) {
    return (
      <div className="lesson">
        {loaded.error ? (
          <section className="lresult">
            <h1>{t.exam.errorTitle}</h1>
            <button className="btn lg" onClick={loaded.reload}>
              {t.app.retry}
            </button>
          </section>
        ) : (
          <p className="loading">{t.exam.loading}</p>
        )}
      </div>
    );
  }
  return exam.result ? <ExamReport exam={exam} result={exam.result} /> : <ExamPlayer exam={exam} onFinish={setFinished} />;
}
