"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { ApiError, type Exam } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import { useI18n } from "@/i18n/I18nProvider";
import { Icon } from "@/components/icons";
import { RichText } from "@/components/RichText";
import type { Selection } from "@/components/lesson/exercises";
import { ExerciseView, fromSubmission, isComplete, toSubmission } from "@/components/lesson/ExerciseView";
import { seededOrder } from "./order";

const RETRY_MS = 3000;

export const clock = (s: number) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;

/**
 * Plays an open practice exam: move freely among the questions, change answers
 * and mark some for review until the time ends. Every change is saved, so the
 * exam survives a reload, and the server says nothing about right or wrong.
 */
export function ExamPlayer({ exam, onFinish }: { exam: Exam; onFinish: (e: Exam) => void }) {
  const { locale, t } = useI18n();
  const api = useApi();
  const x = t.exam;
  const total = exam.questions.length;
  const [at, setAt] = useState(0);
  const [overview, setOverview] = useState(false);
  const [selections, setSelections] = useState<Selection[]>(() => exam.questions.map((q) => fromSubmission(q.exercise, q.submission)));
  const [flags, setFlags] = useState<boolean[]>(() => exam.questions.map((q) => q.flagged));
  const [deadline] = useState(() => Date.now() + exam.secondsLeft * 1000);
  const [left, setLeft] = useState(exam.secondsLeft);
  const [unsaved, setUnsaved] = useState(false);
  const [finishing, setFinishing] = useState(false);
  const [failed, setFailed] = useState(false);

  // Changes wait here by question and go out one at a time, the latest of each.
  const dirty = useRef(new Map<number, { selection: Selection; flagged: boolean }>());
  const draining = useRef<Promise<void> | null>(null);

  const drain = useCallback((): Promise<void> => {
    draining.current ??= (async () => {
      try {
        while (dirty.current.size > 0) {
          const [i, change] = dirty.current.entries().next().value!;
          const ex = exam.questions[i].exercise;
          // A half-answered question is saved as not answered.
          const submission = isComplete(ex, change.selection) ? toSubmission(ex, change.selection) : null;
          await api.answerExam(exam.id, ex.id, submission, change.flagged);
          if (dirty.current.get(i) === change) dirty.current.delete(i);
        }
        setUnsaved(false);
      } catch (e) {
        // The time ran out: nothing else can be saved.
        if (e instanceof ApiError && e.body.code === "exam_over") dirty.current.clear();
        else setUnsaved(true);
      } finally {
        draining.current = null;
      }
    })();
    return draining.current;
  }, [api, exam]);

  const change = (i: number, selection: Selection, flagged: boolean) => {
    dirty.current.set(i, { selection, flagged });
    setSelections((all) => all.map((s, k) => (k === i ? selection : s)));
    setFlags((all) => all.map((f, k) => (k === i ? flagged : f)));
    void drain();
  };

  useEffect(() => {
    if (!unsaved) return;
    const timer = setInterval(() => void drain(), RETRY_MS);
    return () => clearInterval(timer);
  }, [unsaved, drain]);

  const ending = useRef(false);
  const finish = useCallback(
    async (timeUp: boolean) => {
      if (ending.current) return;
      ending.current = true;
      setFinishing(true);
      setFailed(false);
      try {
        // Wait for a save in flight, then send what changed meanwhile.
        await draining.current;
        await drain();
        if (dirty.current.size > 0 && !timeUp) throw new Error("unsaved answers");
        onFinish(await api.completeExam(exam.id));
      } catch {
        ending.current = false;
        setFinishing(false);
        setFailed(true);
      }
    },
    [api, drain, exam.id, onFinish],
  );

  useEffect(() => {
    const timer = setInterval(() => {
      const s = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
      setLeft(s);
      if (s === 0) void finish(true);
    }, 1000);
    return () => clearInterval(timer);
  }, [deadline, finish]);

  const go = useCallback(
    (i: number) => {
      setOverview(i >= total);
      if (i >= 0 && i < total) setAt(i);
      window.scrollTo(0, 0);
    },
    [total],
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (overview || (e.target as HTMLElement | null)?.closest("input, textarea")) return;
      if (e.key === "ArrowRight") go(at + 1);
      if (e.key === "ArrowLeft" && at > 0) go(at - 1);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [at, go, overview]);

  const answered = exam.questions.map((q, i) => isComplete(q.exercise, selections[i]));
  const answeredCount = answered.filter(Boolean).length;
  const ex = exam.questions[at].exercise;
  const count = (ex.type === "order" ? ex.items?.length : ex.options?.length) ?? 0;

  return (
    <div className="lesson exam">
      <header className="lesson-top">
        <Link href={`/${locale}/tracks/${exam.track}`} className="icon-btn" aria-label={x.leave} title={x.leave}>
          <Icon name="close" />
        </Link>
        <div className="exam-bar" role="progressbar" aria-label={t.lesson.progress} aria-valuemin={0} aria-valuemax={total} aria-valuenow={answeredCount}>
          <i style={{ width: `${(answeredCount / total) * 100}%` }} />
        </div>
        <span className="mono">
          {answeredCount}/{total}
        </span>
        <span className={`pill mono ${left <= 300 ? "exam-hurry" : ""}`} role="timer" aria-label={x.timeLeft}>
          {clock(left)}
        </span>
      </header>
      {(unsaved || failed) && (
        <p className="exam-alert" role="alert">
          {failed ? x.finishError : x.saveError}
        </p>
      )}

      {finishing ? (
        <p className="loading">{x.finishing}</p>
      ) : overview ? (
        <main className="lstage">
          <h1 className="prompt">{x.overviewTitle}</h1>
          <p className="exam-sub">{x.overviewBody(answeredCount, total, flags.filter(Boolean).length)}</p>
          <div className="exam-grid">
            {exam.questions.map((q, i) => (
              <button
                key={q.exercise.id}
                className={`${answered[i] ? "answered" : ""} ${flags[i] ? "flagged" : ""}`}
                onClick={() => go(i)}
                aria-label={[x.question(i + 1, total), answered[i] ? x.states.answered : x.states.empty, flags[i] ? x.states.flagged : ""].filter(Boolean).join(", ")}
              >
                {i + 1}
              </button>
            ))}
          </div>
          <p className="exam-legend">
            <i className="answered" /> {x.states.answered} <i /> {x.states.empty} <i className="flagged" /> {x.states.flagged}
          </p>
        </main>
      ) : (
        <main className="lstage">
          <div className="lmeta">
            <span className="kicker">{x.question(at + 1, total)}</span>
            <button className={`manual-btn ${flags[at] ? "flag-on" : ""}`} aria-pressed={flags[at]} onClick={() => change(at, selections[at], !flags[at])}>
              <Icon name="tag" />
              {flags[at] ? x.flagged : x.flag}
            </button>
          </div>
          <h1 className="prompt exam-prompt">
            <RichText text={ex.prompt} />
          </h1>
          <ExerciseView
            key={ex.id}
            exercise={ex}
            selection={selections[at]}
            onChange={(s) => change(at, s, flags[at])}
            verdict={null}
            order={seededOrder(count, exam.id + ex.id)}
            tokenOrder={seededOrder(ex.tokens?.length ?? 0, exam.id + ex.id)}
          />
        </main>
      )}

      {!finishing && (
        <footer className="lfoot">
          <div className="lfoot-inner">
            {overview ? (
              <>
                <button className="btn ghost" onClick={() => go(at)}>
                  {x.backToQuestions}
                </button>
                <button className="btn" onClick={() => void finish(false)}>
                  {x.finish}
                </button>
              </>
            ) : (
              <>
                <button className="btn ghost" onClick={() => go(at - 1)} disabled={at === 0}>
                  {x.previous}
                </button>
                <button className="btn ghost" onClick={() => go(total)}>
                  {x.overview}
                </button>
                <button className="btn" onClick={() => go(at + 1)}>
                  {x.next}
                </button>
              </>
            )}
          </div>
        </footer>
      )}
    </div>
  );
}
