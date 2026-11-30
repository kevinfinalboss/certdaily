"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import { api, ApiError, type AnswerResult, type Completion, type Exercise, type Lesson } from "@/lib/api";
import { setSoundEnabled, sfx } from "@/lib/sound";
import { RichText } from "@/components/RichText";
import { CheckIcon, CloseIcon, CrossIcon, FlameIcon, HeartIcon, SoundIcon } from "@/components/icons";
import { BugExercise, BuildExercise, ChoiceExercise, FillExercise, type Selection, type Verdict } from "./exercises";
import { LessonResult } from "./LessonResult";

const MAX_HEARTS = 5;
const KIND_LABEL: Record<Exercise["type"], string> = {
  choice: "Múltipla escolha",
  fill: "Complete o comando",
  build: "Monte o comando",
  bug: "Encontre o bug",
};
const PRAISE = ["Mandou bem!", "Perfeito!", "Isso aí!", "Certíssimo!"];
const EMPTY: Selection = { choice: null, built: [] };

type Phase = "loading" | "playing" | "finishing" | "done" | "no-hearts" | "error";

function shuffled(n: number) {
  const a = Array.from({ length: n }, (_, i) => i);
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

function solutionText(ex: Exercise, r: AnswerResult) {
  const s = r.solution;
  switch (ex.type) {
    case "choice":
      return `\`${ex.options?.[s.choice ?? 0]}\``;
    case "fill":
      return `\`${[ex.before, ex.options?.[s.choice ?? 0], ex.after].filter(Boolean).join(" ")}\``;
    case "build":
      return `\`${s.tokens?.join(" ")}\``;
    case "bug":
      return `linha ${(s.choice ?? 0) + 1}`;
  }
}

export function LessonPlayer({ lessonName }: { lessonName: string }) {
  const reduceMotion = useReducedMotion();
  const [phase, setPhase] = useState<Phase>("loading");
  const [error, setError] = useState("");
  const [attemptId, setAttemptId] = useState("");
  const [lesson, setLesson] = useState<Lesson | null>(null);
  const [tokenOrder, setTokenOrder] = useState<Record<string, number[]>>({});

  const [queue, setQueue] = useState<number[]>([]);
  const [done, setDone] = useState<Set<number>>(new Set());
  const [turn, setTurn] = useState(0);
  const [hearts, setHearts] = useState(MAX_HEARTS);
  const [heartHit, setHeartHit] = useState(0);
  const [combo, setCombo] = useState(0);
  const [selection, setSelection] = useState<Selection>(EMPTY);
  const [feedback, setFeedback] = useState<AnswerResult | null>(null);
  const [checking, setChecking] = useState(false);
  const [completion, setCompletion] = useState<Completion | null>(null);
  const [sound, setSound] = useState(true);
  const [glow, setGlow] = useState(0);

  const started = useRef<string | null>(null);

  const start = useCallback(() => {
    setPhase("loading");
    api
      .startAttempt(lessonName)
      .then(({ attemptId, lesson }) => {
        setAttemptId(attemptId);
        setLesson(lesson);
        setTokenOrder(
          Object.fromEntries(lesson.exercises.map((e) => [e.id, shuffled(e.tokens?.length ?? 0)])),
        );
        setQueue(lesson.exercises.map((_, i) => i));
        setDone(new Set());
        setHearts(MAX_HEARTS);
        setCombo(0);
        setSelection(EMPTY);
        setFeedback(null);
        setCompletion(null);
        setTurn((t) => t + 1);
        setPhase("playing");
      })
      .catch((e: unknown) => {
        setError(e instanceof ApiError && e.status === 404 ? "Essa lição não existe." : "Não deu para carregar a lição.");
        setPhase("error");
      });
  }, [lessonName]);

  useEffect(() => {
    if (started.current === lessonName) return;
    started.current = lessonName;
    start();
  }, [lessonName, start]);

  const current = lesson && queue.length > 0 ? lesson.exercises[queue[0]] : null;
  const verdict: Verdict = feedback ? (feedback.correct ? "ok" : "bad") : null;
  const progress = lesson ? Math.round((done.size / lesson.exercises.length) * 100) : 0;

  const canCheck = useMemo(() => {
    if (!current || feedback || checking) return false;
    return current.type === "build" ? selection.built.length > 0 : selection.choice !== null;
  }, [current, feedback, checking, selection]);

  const choose = useCallback(
    (i: number) => {
      if (feedback) return;
      sfx.tap();
      setSelection((s) => ({ ...s, choice: i }));
    },
    [feedback],
  );

  const check = useCallback(async () => {
    if (!canCheck || !current) return;
    setChecking(true);
    try {
      const submission =
        current.type === "build"
          ? { tokens: selection.built.map((i) => current.tokens![i]) }
          : { choice: selection.choice! };
      const result = await api.answer(attemptId, current.id, submission);
      const idx = queue[0];
      setFeedback(result);
      if (result.correct) {
        sfx.ok();
        setCombo((c) => c + 1);
        setDone((d) => new Set(d).add(idx));
        setGlow((g) => g + 1);
      } else {
        sfx.bad();
        setCombo(0);
        setHearts((h) => h - 1);
        setHeartHit((n) => n + 1);
      }
    } catch {
      setError("Perdemos a conexão com o servidor. Tente de novo.");
      setPhase("error");
    } finally {
      setChecking(false);
    }
  }, [attemptId, canCheck, current, queue, selection]);

  const next = useCallback(async () => {
    if (!feedback) return;
    const [head, ...rest] = queue;
    const remaining = feedback.correct ? rest : [...rest, head];
    setFeedback(null);
    setSelection(EMPTY);

    if (!feedback.correct && hearts <= 0) {
      setPhase("no-hearts");
      return;
    }
    if (remaining.length === 0) {
      setPhase("finishing");
      try {
        setCompletion(await api.complete(attemptId));
        setPhase("done");
      } catch {
        setError("Não deu para salvar seu progresso.");
        setPhase("error");
      }
      return;
    }
    setQueue(remaining);
    setTurn((t) => t + 1);
  }, [attemptId, feedback, hearts, queue]);

  const skip = useCallback(() => {
    if (feedback || queue.length < 2) return;
    setQueue(([head, ...rest]) => [...rest, head]);
    setSelection(EMPTY);
    setTurn((t) => t + 1);
  }, [feedback, queue.length]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      if (target?.closest("button, a") && (e.key === "Enter" || e.key === " ")) return;
      if (e.key === "Enter") {
        e.preventDefault();
        if (feedback) next();
        else check();
        return;
      }
      const n = Number.parseInt(e.key, 10);
      if (current?.type === "choice" && !feedback && n >= 1 && n <= (current.options?.length ?? 0)) choose(n - 1);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [check, choose, current, feedback, next]);

  const toggleSound = () => {
    setSound((s) => {
      setSoundEnabled(!s);
      return !s;
    });
  };

  const slide = reduceMotion
    ? { initial: { opacity: 0 }, animate: { opacity: 1 }, exit: { opacity: 0 } }
    : { initial: { x: 48, opacity: 0 }, animate: { x: 0, opacity: 1 }, exit: { x: -48, opacity: 0 } };

  let body: React.ReactNode = null;
  if (phase === "loading" || phase === "finishing") {
    body = <div className="notice">{phase === "loading" ? "Preparando a lição…" : "Salvando seu progresso…"}</div>;
  } else if (phase === "error") {
    body = (
      <section className="result">
        <h1 style={{ color: "var(--bad)" }}>Algo deu errado</h1>
        <p className="sub">{error}</p>
        <button className="btn" onClick={start}>
          Tentar de novo
        </button>
      </section>
    );
  } else if (phase === "no-hearts") {
    body = (
      <section className="result">
        <div className="hearts" style={{ opacity: 0.35 }}>
          <span style={{ width: 72, height: 72, display: "inline-block" }}>
            <HeartIcon />
          </span>
        </div>
        <h1 style={{ color: "var(--bad)" }}>Suas vidas acabaram</h1>
        <p className="sub">No plano Pro as vidas são ilimitadas. No Free, elas recarregam com o tempo.</p>
        <button className="btn" onClick={start}>
          Recomeçar lição
        </button>
      </section>
    );
  } else if (phase === "done" && completion && lesson) {
    body = <LessonResult result={completion} subtitle={lesson.title} />;
  } else if (current) {
    body = (
      <AnimatePresence mode="wait" initial={false}>
        <motion.main
          key={turn}
          className={`stage ${feedback ? "locked" : ""}`}
          transition={{ type: "spring", stiffness: 420, damping: 32 }}
          {...slide}
        >
          <div className="meta">
            <span className="kind">{KIND_LABEL[current.type]}</span>
            {combo >= 2 && (
              <span className="combo" key={combo}>
                <FlameIcon />
                {combo} seguidas!
              </span>
            )}
          </div>
          <h2 className="prompt">
            <RichText text={current.prompt} />
          </h2>
          {current.type === "choice" && (
            <ChoiceExercise exercise={current} selection={selection} verdict={verdict} onChoose={choose} />
          )}
          {current.type === "fill" && (
            <FillExercise
              exercise={current}
              selection={selection}
              verdict={verdict}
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
          {current.type === "bug" && (
            <BugExercise exercise={current} selection={selection} verdict={verdict} onChoose={choose} />
          )}
        </motion.main>
      </AnimatePresence>
    );
  }

  const playing = phase === "playing" && current;

  return (
    <div className="lesson">
      <header className="topbar">
        <Link href="/" className="icon-btn" aria-label="Sair da lição">
          <CloseIcon />
        </Link>
        <div
          className="progress"
          role="progressbar"
          aria-label="Progresso da lição"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={progress}
        >
          <div
            key={glow}
            className={`progress-fill ${glow > 0 ? "glow" : ""} ${combo >= 3 ? "hot" : ""}`}
            style={{ width: `${phase === "done" ? 100 : progress}%` }}
          />
        </div>
        <div key={heartHit} className={`hearts ${heartHit > 0 ? "hit" : ""}`} aria-label={`${hearts} vidas`}>
          <HeartIcon />
          <span>{hearts}</span>
        </div>
        <button className="icon-btn" onClick={toggleSound} aria-label={sound ? "Desligar som" : "Ligar som"}>
          <SoundIcon on={sound} />
        </button>
      </header>

      {body}

      {playing && (
        <footer className="footer">
          <button className="btn ghost" onClick={skip} disabled={!!feedback || queue.length < 2}>
            Pular
          </button>
          <button className="btn" onClick={check} disabled={!canCheck}>
            {checking ? "Verificando…" : "Verificar"}
          </button>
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
            transition={{ type: "spring", stiffness: 380, damping: 30 }}
          >
            <div className="sheet-inner">
              <div className="sheet-badge">{feedback.correct ? <CheckIcon /> : <CrossIcon />}</div>
              <div className="sheet-text">
                <p className="sheet-title">
                  {feedback.correct
                    ? combo >= 3
                      ? `${combo} seguidas!`
                      : PRAISE[turn % PRAISE.length]
                    : "Quase lá"}
                </p>
                <p className="sheet-body">
                  {!feedback.correct && (
                    <span className="answer">
                      Resposta certa: <RichText text={solutionText(current, feedback)} />
                    </span>
                  )}
                  <RichText text={feedback.solution.explanation} />
                </p>
              </div>
              <button className={`btn ${verdict}`} onClick={next} autoFocus>
                Continuar
              </button>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
