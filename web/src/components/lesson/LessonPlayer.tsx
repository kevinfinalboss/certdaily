"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import { ApiError, type AnswerResult, type CheckpointResult, type Completion, type Exercise, type Lesson, type Recall } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import { setSoundEnabled, sfx } from "@/lib/sound";
import { useI18n } from "@/i18n/I18nProvider";
import type { Dictionary } from "@/i18n/dictionaries";
import { RichText } from "@/components/RichText";
import { Icon } from "@/components/icons";
import {
  BugExercise,
  BuildExercise,
  CardExercise,
  ChoiceExercise,
  CommandExercise,
  FillExercise,
  MatchExercise,
  MultiExercise,
  OrderExercise,
  SelectExercise,
  YesNoExercise,
  type Selection,
  type Verdict,
} from "./exercises";
import { ManualDrawer } from "./ManualDrawer";
import { LessonResult } from "./LessonResult";
import { CheckpointResultView } from "./CheckpointResult";

const BUDGET = 5;
const EMPTY: Selection = { choice: null, built: [], text: "", pairs: [], yes: [] };

type Phase = "loading" | "playing" | "finishing" | "done" | "exhausted" | "error";

function shuffled(n: number) {
  const a = Array.from({ length: n }, (_, i) => i);
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

function expected(ex: Exercise, r: AnswerResult, t: Dictionary) {
  const s = r.solution;
  switch (ex.type) {
    case "choice":
      return `\`${ex.options?.[s.choice ?? 0]}\``;
    case "fill":
      return `\`${[ex.before, ex.options?.[s.choice ?? 0], ex.after].filter(Boolean).join(" ")}\``;
    case "build":
      return `\`${s.tokens?.join(" ")}\``;
    case "bug":
      return t.lesson.line((s.choice ?? 0) + 1);
    case "command":
      return `\`${s.command ?? ""}\``;
    case "card":
      return ex.back ?? "";
    case "select":
      return [ex.before, `**${ex.options?.[s.choice ?? 0]}**`, ex.after].filter(Boolean).join(" ");
    case "multi":
      return (s.choices ?? []).map((i) => ex.options?.[i]).join(" · ");
    case "order":
      return (s.choices ?? []).map((i, pos) => `${pos + 1}. ${ex.items?.[i]}`).join("  ");
    case "match":
      return (s.pairs ?? []).map((o, i) => `${ex.items?.[i]} → ${ex.options?.[o]}`).join(" · ");
    case "yesno":
      return (s.yes ?? []).map((y, i) => `${ex.statements?.[i]}: ${y ? t.lesson.exam.yes : t.lesson.exam.no}`).join(" · ");
  }
}

const RECALLS: Recall[] = ["again", "hard", "good", "easy"];

/** A round of a certification module's checkpoint. */
export type CheckpointRef = { track: string; unit: string };

/** The manual page for an exercise: its own, or else the lesson's first concept. */
function manualFor(ex: Exercise, lesson: Lesson | null): string | undefined {
  return ex.manual ?? lesson?.concepts[0]?.name;
}

/**
 * Plays a lesson, with shift a daily review shift, or with checkpoint the round
 * that closes a module of a certification track. They share the player; only
 * the API calls, a few labels and the rules differ: a checkpoint asks each
 * exercise once, with no second tries and no error budget.
 */
export function LessonPlayer({
  lessonName,
  shift = false,
  checkpoint,
}: {
  lessonName?: string;
  shift?: boolean;
  checkpoint?: CheckpointRef;
}) {
  const { locale, t } = useI18n();
  const api = useApi();
  const reduceMotion = useReducedMotion();
  const [phase, setPhase] = useState<Phase>("loading");
  const [error, setError] = useState("");
  const [attemptId, setAttemptId] = useState("");
  const [lesson, setLesson] = useState<Lesson | null>(null);
  const [tokenOrder, setTokenOrder] = useState<Record<string, number[]>>({});
  // Options are shown in a random order so the answer is never in a predictable spot.
  const [optionOrder, setOptionOrder] = useState<Record<string, number[]>>({});

  const [queue, setQueue] = useState<number[]>([]);
  const [done, setDone] = useState<Set<number>>(new Set());
  const [turn, setTurn] = useState(0);
  const [budget, setBudget] = useState(BUDGET);
  const [budgetHit, setBudgetHit] = useState(0);
  const [combo, setCombo] = useState(0);
  const [selection, setSelection] = useState<Selection>(EMPTY);
  const [manualOpen, setManualOpen] = useState(false);
  const [feedback, setFeedback] = useState<AnswerResult | null>(null);
  const [checking, setChecking] = useState(false);
  const [completion, setCompletion] = useState<Completion | null>(null);
  const [checkpointResult, setCheckpointResult] = useState<CheckpointResult | null>(null);
  const [flipped, setFlipped] = useState(false);
  // The item a tapped option goes to in a match exercise.
  const [matchRow, setMatchRow] = useState(0);
  const [sound, setSound] = useState(true);

  const started = useRef<string | null>(null);
  const cpTrack = checkpoint?.track;
  const cpUnit = checkpoint?.unit;
  const source = useMemo(
    () =>
      cpTrack && cpUnit
        ? {
            start: () => api.startCheckpoint(cpTrack, cpUnit),
            answer: api.answerCheckpoint,
            complete: async (id: string) => {
              setCheckpointResult(await api.completeCheckpoint(id));
              return null;
            },
          }
        : shift
          ? { start: api.startShift, answer: api.answerShift, complete: api.completeShift }
          : { start: () => api.startAttempt(lessonName ?? ""), answer: api.answer, complete: api.complete },
    [api, lessonName, shift, cpTrack, cpUnit],
  );
  const isCheckpoint = Boolean(cpTrack && cpUnit);
  const trackHref = cpTrack ? `/${locale}/tracks/${cpTrack}` : `/${locale}/learn`;

  const start = useCallback(() => {
    setPhase("loading");
    source
      .start()
      .then(({ attemptId, lesson }) => {
        setAttemptId(attemptId);
        setLesson(lesson);
        setTokenOrder(Object.fromEntries(lesson.exercises.map((e) => [e.id, shuffled(e.tokens?.length ?? 0)])));
        setOptionOrder(
          Object.fromEntries(lesson.exercises.map((e) => [e.id, shuffled((e.type === "order" ? e.items?.length : e.options?.length) ?? 0)])),
        );
        setQueue(lesson.exercises.map((_, i) => i));
        setDone(new Set());
        setBudget(BUDGET);
        setCombo(0);
        setSelection(EMPTY);
        setFeedback(null);
        setCompletion(null);
        setCheckpointResult(null);
        setFlipped(false);
        setTurn((n) => n + 1);
        setPhase("playing");
      })
      .catch((e: unknown) => {
        const code = e instanceof ApiError ? e.body.code : undefined;
        if (code === "lessons_pending") setError(t.checkpoint.errorPending);
        else if (code === "module_locked") setError(isCheckpoint ? t.checkpoint.errorLocked : t.cert.locked);
        else if (shift && e instanceof ApiError && e.status === 409) setError(t.shift.nothingDue);
        else setError(e instanceof ApiError && e.status === 404 ? t.lesson.errorNotFound : t.lesson.errorLoad);
        setPhase("error");
      });
  }, [source, shift, isCheckpoint, t]);

  useEffect(() => {
    const key = `${locale}:${isCheckpoint ? `checkpoint:${cpTrack}/${cpUnit}` : shift ? "shift" : lessonName}`;
    if (started.current === key) return;
    started.current = key;
    start();
  }, [locale, lessonName, shift, isCheckpoint, cpTrack, cpUnit, start]);

  const current = lesson && queue.length > 0 ? lesson.exercises[queue[0]] : null;
  const verdict: Verdict = feedback ? (feedback.correct ? "ok" : "bad") : null;

  const canCheck = useMemo(() => {
    if (!current || feedback || checking) return false;
    if (current.type === "card") return false;
    if (current.type === "build") return selection.built.length > 0;
    if (current.type === "multi") return selection.built.length === (current.choose ?? 0);
    if (current.type === "order") return selection.built.length === (current.items?.length ?? 0);
    if (current.type === "match")
      return (current.items ?? []).every((_, i) => selection.pairs[i] !== null && selection.pairs[i] !== undefined);
    if (current.type === "yesno") return (current.statements ?? []).every((_, i) => typeof selection.yes[i] === "boolean");
    if (current.type === "command") return selection.text.trim() !== "";
    return selection.choice !== null;
  }, [current, feedback, checking, selection]);

  const choose = useCallback(
    (i: number) => {
      if (feedback) return;
      sfx.tap();
      setSelection((s) => ({ ...s, choice: i }));
    },
    [feedback],
  );

  const toggleMulti = useCallback(
    (i: number) => {
      if (feedback || !current) return;
      sfx.tap();
      setSelection((s) => {
        if (s.built.includes(i)) return { ...s, built: s.built.filter((x) => x !== i) };
        // Picking one more than asked drops the oldest pick, like a radio group with N slots.
        const built = [...s.built, i];
        return { ...s, built: built.length > (current.choose ?? 0) ? built.slice(1) : built };
      });
    },
    [feedback, current],
  );

  const check = useCallback(async () => {
    if (!canCheck || !current) return;
    setChecking(true);
    try {
      const submission =
        current.type === "build"
          ? { tokens: selection.built.map((i) => current.tokens![i]) }
          : current.type === "command"
            ? { text: selection.text }
            : current.type === "multi" || current.type === "order"
              ? { choices: selection.built }
              : current.type === "match"
                ? { pairs: selection.pairs.map((p) => p ?? -1) }
                : current.type === "yesno"
                  ? { yes: selection.yes.map(Boolean) }
                  : { choice: selection.choice! };
      const result = await source.answer(attemptId, current.id, submission);
      const idx = queue[0];
      setFeedback(result);
      if (result.correct) {
        sfx.ok();
        setCombo((c) => c + 1);
        setDone((d) => new Set(d).add(idx));
      } else {
        sfx.bad();
        setCombo(0);
        if (!isCheckpoint) {
          setBudget((b) => b - 1);
          setBudgetHit((n) => n + 1);
        }
      }
    } catch {
      setError(t.lesson.errorConnection);
      setPhase("error");
    } finally {
      setChecking(false);
    }
  }, [source, attemptId, canCheck, current, queue, selection, isCheckpoint, t]);

  /**
   * Moves on after an answer: a right one leaves the queue, a wrong one comes
   * back at the end, except in a checkpoint, where each exercise is asked once.
   */
  const advance = useCallback(
    async (correct: boolean, spendsBudget: boolean) => {
      const [head, ...rest] = queue;
      const remaining = correct || isCheckpoint ? rest : [...rest, head];
      setFeedback(null);
      setSelection(EMPTY);
      setFlipped(false);
      setMatchRow(0);

      if (!correct && spendsBudget && !isCheckpoint && budget <= 0) {
        setPhase("exhausted");
        return;
      }
      if (remaining.length === 0) {
        setPhase("finishing");
        try {
          const c = await source.complete(attemptId);
          if (c) setCompletion(c);
          setPhase("done");
        } catch {
          setError(t.lesson.errorSave);
          setPhase("error");
        }
        return;
      }
      setQueue(remaining);
      setTurn((n) => n + 1);
    },
    [source, attemptId, budget, queue, isCheckpoint, t],
  );

  const next = useCallback(async () => {
    if (!feedback) return;
    await advance(feedback.correct, true);
  }, [advance, feedback]);

  /** Rates a flashcard. Forgetting it brings it back later in the lesson, at no cost. */
  const rate = useCallback(
    async (recall: Recall) => {
      if (!current || current.type !== "card" || !flipped || checking) return;
      setChecking(true);
      try {
        const result = await source.answer(attemptId, current.id, { recall });
        const idx = queue[0];
        if (result.correct) {
          sfx.ok();
          setDone((d) => new Set(d).add(idx));
        } else {
          sfx.tap();
        }
        await advance(result.correct, false);
      } catch {
        setError(t.lesson.errorConnection);
        setPhase("error");
      } finally {
        setChecking(false);
      }
    },
    [source, attemptId, advance, checking, current, flipped, queue, t],
  );

  const flip = useCallback(() => {
    if (current?.type !== "card" || flipped) return;
    sfx.tap();
    setFlipped(true);
  }, [current, flipped]);

  const skip = useCallback(() => {
    if (feedback || queue.length < 2) return;
    setQueue(([head, ...rest]) => [...rest, head]);
    setSelection(EMPTY);
    setFlipped(false);
    setMatchRow(0);
    setTurn((n) => n + 1);
  }, [feedback, queue.length]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (manualOpen) return;
      const target = e.target as HTMLElement | null;
      if (target?.closest("button, a") && (e.key === "Enter" || e.key === " ")) return;
      if (current?.type === "card" && !feedback) {
        const n = Number.parseInt(e.key, 10);
        if (!flipped && (e.key === "Enter" || e.key === " ")) {
          e.preventDefault();
          flip();
        } else if (flipped && n >= 1 && n <= RECALLS.length) {
          rate(RECALLS[n - 1]);
        }
        return;
      }
      if (e.key === "Enter") {
        e.preventDefault();
        if (feedback) next();
        else check();
        return;
      }
      if (target?.closest("input, textarea")) return;
      const n = Number.parseInt(e.key, 10);
      const count = current?.type === "choice" || current?.type === "fill" || current?.type === "select" ? (current.options?.length ?? 0) : 0;
      if (!feedback && n >= 1 && n <= count) choose(optionOrder[current!.id]?.[n - 1] ?? n - 1);
      if (!feedback && current?.type === "multi" && n >= 1 && n <= (current.options?.length ?? 0)) {
        toggleMulti(optionOrder[current.id]?.[n - 1] ?? n - 1);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [check, choose, current, feedback, next, optionOrder, manualOpen, flip, flipped, rate, toggleMulti]);

  const toggleSound = () => {
    setSoundEnabled(!sound);
    setSound(!sound);
  };

  const slide = reduceMotion
    ? { initial: { opacity: 0 }, animate: { opacity: 1 }, exit: { opacity: 0 } }
    : { initial: { x: 36, opacity: 0 }, animate: { x: 0, opacity: 1 }, exit: { x: -36, opacity: 0 } };

  let body: React.ReactNode = null;
  if (phase === "loading" || phase === "finishing") {
    body = (
      <p className="loading">
        {phase === "loading" ? (isCheckpoint ? t.checkpoint.preparing : t.lesson.preparing) : t.lesson.saving}
      </p>
    );
  } else if (phase === "error" || phase === "exhausted") {
    const exhausted = phase === "exhausted";
    body = (
      <section className="lresult">
        <div>
          <span className="kicker">exit 1</span>
          <h1 style={{ marginTop: 10 }}>{exhausted ? t.lesson.budgetTitle : t.lesson.errorTitle}</h1>
        </div>
        <p className="sub" style={{ marginTop: 0 }}>
          {exhausted ? t.lesson.budgetBody : error}
        </p>
        <button className="btn lg" onClick={start}>
          <span>{exhausted ? t.lesson.restart : t.lesson.tryAgain}</span>
          <kbd>⏎</kbd>
        </button>
      </section>
    );
  } else if (phase === "done" && checkpointResult && lesson) {
    body = <CheckpointResultView result={checkpointResult} module={lesson.title} trackHref={trackHref} onRetry={start} />;
  } else if (phase === "done" && completion && lesson) {
    body = (
      <LessonResult
        result={completion}
        command={shift ? "certdaily oncall run" : `certdaily lesson run ${lesson.name}`}
        exerciseCount={lesson.exercises.length}
      />
    );
  } else if (current) {
    body = (
      <AnimatePresence mode="wait" initial={false}>
        <motion.main
          key={turn}
          className={`lstage ${feedback ? "locked" : ""}`}
          transition={{ type: "spring", stiffness: 420, damping: 34 }}
          {...slide}
        >
          <div className="lmeta">
            <span className="kicker">{t.lesson.kinds[current.type]}</span>
            {current.source && <span className="lsource mono">{current.source}</span>}
            {manualFor(current, lesson) && (
              <button type="button" className="manual-btn" onClick={() => setManualOpen(true)}>
                <Icon name="book" />
                {t.lesson.manual}
              </button>
            )}
            {combo >= 2 && (
              <span className="combo" key={combo}>
                {t.lesson.combo(combo)}
              </span>
            )}
          </div>
          <h2 className="prompt">
            <RichText text={current.prompt} />
          </h2>
          {current.type === "choice" && (
            <ChoiceExercise exercise={current} selection={selection} verdict={verdict} order={optionOrder[current.id]} onChoose={choose} />
          )}
          {current.type === "fill" && (
            <FillExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              order={optionOrder[current.id]}
              onChoose={choose}
              onClear={() => !feedback && setSelection(EMPTY)}
            />
          )}
          {current.type === "build" && (
            <BuildExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              order={tokenOrder[current.id] ?? []}
              onAdd={(i) => {
                if (feedback) return;
                sfx.tap();
                setSelection((s) => ({ ...s, built: [...s.built, i] }));
              }}
              onRemove={(pos) => {
                if (feedback) return;
                sfx.tap();
                setSelection((s) => ({ ...s, built: s.built.filter((_, p) => p !== pos) }));
              }}
            />
          )}
          {current.type === "bug" && <BugExercise exercise={current} selection={selection} verdict={verdict} onChoose={choose} />}
          {current.type === "card" && <CardExercise exercise={current} flipped={flipped} onFlip={flip} />}
          {current.type === "multi" && (
            <MultiExercise exercise={current} selection={selection} verdict={verdict} order={optionOrder[current.id]} onToggle={toggleMulti} />
          )}
          {current.type === "select" && (
            <SelectExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              order={optionOrder[current.id]}
              onChoose={choose}
              onClear={() => !feedback && setSelection(EMPTY)}
            />
          )}
          {current.type === "yesno" && (
            <YesNoExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              onAnswer={(row, v) => {
                if (feedback) return;
                sfx.tap();
                setSelection((s) => {
                  const yes = [...s.yes];
                  yes[row] = v;
                  return { ...s, yes };
                });
              }}
            />
          )}
          {current.type === "match" && (
            <MatchExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              order={optionOrder[current.id]}
              active={matchRow}
              onActivate={(row) => !feedback && setMatchRow(row)}
              onPlace={(row, option) => {
                if (feedback) return;
                sfx.tap();
                const items = current.items?.length ?? 0;
                setSelection((s) => {
                  const pairs = [...s.pairs];
                  pairs[row] = option;
                  // Move on to the next item still without an option.
                  const nextEmpty = Array.from({ length: items }, (_, k) => (row + 1 + k) % items).find(
                    (k) => pairs[k] === null || pairs[k] === undefined,
                  );
                  if (nextEmpty !== undefined) setMatchRow(nextEmpty);
                  return { ...s, pairs };
                });
              }}
              onClear={(row) => {
                if (feedback) return;
                setSelection((s) => {
                  const pairs = [...s.pairs];
                  pairs[row] = null;
                  return { ...s, pairs };
                });
                setMatchRow(row);
              }}
            />
          )}
          {current.type === "order" && (
            <OrderExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              order={optionOrder[current.id]}
              onAdd={(i) => {
                if (feedback) return;
                sfx.tap();
                setSelection((s) => (s.built.includes(i) ? s : { ...s, built: [...s.built, i] }));
              }}
              onRemove={(pos) => {
                if (feedback) return;
                sfx.tap();
                setSelection((s) => ({ ...s, built: s.built.filter((_, p) => p !== pos) }));
              }}
            />
          )}
          {current.type === "command" && (
            <CommandExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
              onType={(text) => !feedback && setSelection((s) => ({ ...s, text }))}
            />
          )}
        </motion.main>
      </AnimatePresence>
    );
  }

  const exercises = lesson?.exercises ?? [];
  const playing = phase === "playing" && current;

  return (
    <div className="lesson">
      <header className="lesson-top">
        <Link href={isCheckpoint ? trackHref : `/${locale}/learn`} className="icon-btn" aria-label={t.lesson.exit}>
          <Icon name="close" />
        </Link>
        <div
          className="lsteps"
          role="progressbar"
          aria-label={t.lesson.progress}
          aria-valuemin={0}
          aria-valuemax={exercises.length}
          aria-valuenow={done.size}
        >
          {exercises.map((_, i) => (
            <i key={i} className={phase === "done" || done.has(i) ? "done" : queue[0] === i && phase === "playing" ? "now" : ""} />
          ))}
        </div>
        {isCheckpoint ? (
          <span className="pill mono">checkpoint</span>
        ) : (
        <span
          key={budgetHit}
          className={`pill ${budgetHit > 0 ? "hit" : ""}`}
          aria-label={t.lesson.budget(budget)}
          title={t.lesson.budget(budget)}
        >
          <span className="budget">
            {Array.from({ length: BUDGET }, (_, i) => (
              <i key={i} className={i < budget ? "" : "spent"} />
            ))}
          </span>
        </span>
        )}
        <button className="icon-btn" onClick={toggleSound} aria-label={sound ? t.lesson.soundOff : t.lesson.soundOn}>
          <Icon name={sound ? "soundOn" : "soundOff"} />
        </button>
      </header>

      {body}

      {manualOpen && current && manualFor(current, lesson) && (
        <ManualDrawer name={manualFor(current, lesson)!} onClose={() => setManualOpen(false)} />
      )}

      {playing && !feedback && current?.type === "card" && (
        <footer className="lfoot">
          <div className="lfoot-inner card-foot">
            {flipped ? (
              <div className="recall" role="group" aria-label={t.lesson.card.rate}>
                {RECALLS.map((r, i) => (
                  <button key={r} className={`btn ${r === "again" ? "ghost danger" : r === "easy" ? "" : "ghost"}`} onClick={() => rate(r)} disabled={checking}>
                    <span>{t.lesson.card[r]}</span>
                    <kbd>{i + 1}</kbd>
                  </button>
                ))}
              </div>
            ) : (
              <>
                <button className="btn ghost" onClick={skip} disabled={queue.length < 2}>
                  {t.lesson.skip}
                </button>
                <button className="btn" onClick={flip}>
                  <span>{t.lesson.card.show}</span>
                  <kbd>⏎</kbd>
                </button>
              </>
            )}
          </div>
        </footer>
      )}

      {playing && !feedback && current?.type !== "card" && (
        <footer className="lfoot">
          <div className="lfoot-inner">
            <button className="btn ghost" onClick={skip} disabled={queue.length < 2}>
              {t.lesson.skip}
            </button>
            <button className="btn" onClick={check} disabled={!canCheck}>
              <span>{checking ? t.lesson.checking : t.lesson.check}</span>
              <kbd>⏎</kbd>
            </button>
          </div>
        </footer>
      )}

      <AnimatePresence>
        {feedback && current && (
          <motion.div
            className={`sheet ${verdict}`}
            aria-live="polite"
            initial={{ y: "110%" }}
            animate={{ y: 0 }}
            exit={{ y: "110%" }}
            transition={{ type: "spring", stiffness: 380, damping: 32 }}
          >
            <div className="sheet-inner">
              <div className="sheet-text">
                <p className="sheet-title">
                  <span className="status-tag">{feedback.correct ? t.lesson.pass : t.lesson.fail}</span>
                  {feedback.correct
                    ? combo >= 3
                      ? t.lesson.combo(combo)
                      : t.lesson.praise[turn % t.lesson.praise.length]
                    : t.lesson.almost}
                </p>
                <p className="sheet-body">
                  {!feedback.correct && (
                    <span className="answer">
                      {t.lesson.correctAnswer} <RichText text={expected(current, feedback, t)} />
                    </span>
                  )}
                  <RichText text={feedback.solution.explanation} />
                </p>
                {lesson && lesson.concepts.length > 0 && (
                  <p className="sheet-more">
                    <span>{t.man.learnMore}</span>
                    {lesson.concepts.map((c) => (
                      // A new tab keeps the attempt running while the learner reads.
                      <a key={c.name} href={`/${locale}/man/${c.name}`} target="_blank" rel="noreferrer">
                        {c.title} ↗
                      </a>
                    ))}
                  </p>
                )}
              </div>
              <button className={`btn ${verdict}`} onClick={next} autoFocus>
                <span>{t.lesson.continue}</span>
                <kbd>⏎</kbd>
              </button>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
