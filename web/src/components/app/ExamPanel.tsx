"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type { Track } from "@/lib/api";
import { useApi, useLoad } from "@/lib/useApi";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";

/** Starts or resumes the practice exam of a certification track, with the past scores. */
export function ExamPanel({ track }: { track: Track }) {
  const { locale, t } = useI18n();
  const api = useApi();
  const router = useRouter();
  const info = useLoad(() => api.exams(track.name), api);
  const [starting, setStarting] = useState(false);
  const [failed, setFailed] = useState(false);
  const x = info.data;
  if (!x) return null;

  const start = () => {
    setStarting(true);
    setFailed(false);
    api
      .startExam(track.name)
      .then(({ id }) => router.push(`/${locale}/exam/${id}`))
      .catch(() => {
        setFailed(true);
        setStarting(false);
      });
  };

  return (
    <section className="exam-panel">
      <div className="exam-about">
        <h2>{t.exam.title}</h2>
        <p className="mono">{t.exam.about(x.questions, x.minutes, x.passScore, x.maxScore)}</p>
        <p>{t.exam.pool(x.pool)}</p>
        {track.units.some((u) => u.locked) && <p>{t.exam.early}</p>}
        {failed && <p role="alert">{t.app.apiDown}</p>}
      </div>
      <button className="btn" onClick={start} disabled={starting}>
        {x.open ? t.exam.resume(Math.ceil(x.open.secondsLeft / 60)) : t.exam.start}
      </button>
      {x.history.length > 0 && (
        <ul className="exam-history" aria-label={t.exam.history}>
          {x.history.slice(0, 6).map((h) => (
            <li key={h.id}>
              <Link href={`/${locale}/exam/${h.id}`} className={h.passed ? "ok" : "bad"}>
                <b>{h.score}</b>
                <span>{new Date(h.completedAt).toLocaleDateString(localeTags[locale], { day: "2-digit", month: "short" })}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
