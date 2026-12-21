"use client";

import { useState } from "react";
import Link from "next/link";
import type { Exam, ExamQuestion, ExamResult } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { Icon } from "@/components/icons";
import { RichText } from "@/components/RichText";
import { ExerciseView, expectedAnswer, fromSubmission } from "@/components/lesson/ExerciseView";
import { clock } from "./ExamPlayer";
import { seededOrder } from "./order";

/** The score of a finished practice exam, by module and question by question. */
export function ExamReport({ exam, result }: { exam: Exam; result: ExamResult }) {
  const { locale, t } = useI18n();
  const x = t.exam;
  const [onlyWrong, setOnlyWrong] = useState(true);
  const trackHref = `/${locale}/tracks/${exam.track}`;
  const shown = exam.questions.map((q, i) => ({ q, i })).filter(({ q }) => !onlyWrong || q.points < (q.maxPoints ?? 0));

  return (
    <div className="lesson exam">
      <header className="lesson-top">
        <Link href={trackHref} className="icon-btn" aria-label={x.back}>
          <Icon name="close" />
        </Link>
        <span className="mono">
          {x.title} · {exam.title}
        </span>
      </header>
      <main className="exam-report">
        <section className={`exam-score ${result.passed ? "ok" : "bad"}`}>
          <h1>{result.passed ? x.passed : x.failed}</h1>
          <p className="exam-number">
            <b>{result.score}</b> / {result.maxScore}
          </p>
          <div className="exam-scale" aria-hidden>
            <i style={{ width: `${(result.score / result.maxScore) * 100}%` }} />
            <span style={{ left: `${(result.passScore / result.maxScore) * 100}%` }} />
          </div>
          <p className="mono">
            {[x.need(result.passScore), `${x.time} ${clock(result.durationSeconds)}`, result.xpAwarded > 0 ? x.xp(result.xpAwarded) : ""]
              .filter(Boolean)
              .join(" · ")}
          </p>
          <p className="exam-sub">{x.estimate}</p>
        </section>

        <section>
          <h2>{x.byModule}</h2>
          <div className="exam-units">
            {result.units
              .filter((u) => u.maxPoints > 0)
              .map((u) => {
                const pct = Math.round((u.points / u.maxPoints) * 100);
                return (
                  <div key={u.id}>
                    <span>{u.title}</span>
                    <span className="mono">
                      {u.points}/{u.maxPoints} {x.points} · {pct}%
                    </span>
                    <div className={`exam-bar ${pct >= (result.passScore / result.maxScore) * 100 ? "ok" : "bad"}`}>
                      <i style={{ width: `${pct}%` }} />
                    </div>
                  </div>
                );
              })}
          </div>
        </section>

        <section>
          <div className="exam-review-head">
            <h2>{x.review}</h2>
            <label>
              <input type="checkbox" checked={onlyWrong} onChange={(e) => setOnlyWrong(e.target.checked)} /> {x.onlyWrong}
            </label>
          </div>
          {shown.length === 0 && <p className="exam-sub">{x.allRight}</p>}
          <div className="exam-review">
            {shown.map(({ q, i }) => (
              <ReviewItem key={q.exercise.id} examId={exam.id} number={i + 1} q={q} />
            ))}
          </div>
        </section>
        <Link href={trackHref} className="btn lg">
          {x.back}
        </Link>
      </main>
    </div>
  );
}

function ReviewItem({ examId, number, q }: { examId: string; number: number; q: ExamQuestion }) {
  const { locale, t } = useI18n();
  const [open, setOpen] = useState(false);
  const ex = q.exercise;
  const max = q.maxPoints ?? 0;
  const right = q.points === max;
  const count = (ex.type === "order" ? ex.items?.length : ex.options?.length) ?? 0;
  return (
    <details className={right ? "ok" : "bad"} onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary>
        <span className="mono">{number}</span>
        <span>
          <RichText text={ex.type === "select" ? `${ex.before ?? ""} … ${ex.after ?? ""}` : ex.prompt} />
        </span>
        <span className="mono">{q.submission ? `${q.points}/${max}` : t.exam.noAnswer}</span>
      </summary>
      {open && (
        <div className="exam-answer">
          <div className="locked">
            <ExerciseView
              exercise={ex}
              selection={fromSubmission(ex, q.submission)}
              onChange={() => {}}
              verdict={q.submission ? (right ? "ok" : "bad") : null}
              locked
              order={seededOrder(count, examId + ex.id)}
              tokenOrder={seededOrder(ex.tokens?.length ?? 0, examId + ex.id)}
            />
          </div>
          {!right && q.solution && (
            <p>
              <b>{t.lesson.correctAnswer}</b> <RichText text={expectedAnswer(ex, q.solution, t)} />
            </p>
          )}
          <p>
            <RichText text={q.solution?.explanation} />
          </p>
          {ex.manual && (
            <Link href={`/${locale}/man/${ex.manual}`} target="_blank">
              {t.lesson.manual} ↗
            </Link>
          )}
        </div>
      )}
    </details>
  );
}
