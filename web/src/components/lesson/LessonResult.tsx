"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import type { Completion } from "@/lib/api";
import { sfx } from "@/lib/sound";
import { useI18n } from "@/i18n/I18nProvider";

function useCountUp(to: number, ms: number, delay: number) {
  const [value, setValue] = useState(0);
  useEffect(() => {
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    let raf = 0;
    const timer = window.setTimeout(() => {
      const t0 = performance.now();
      const step = (now: number) => {
        const p = reduce ? 1 : Math.min(1, (now - t0) / ms);
        setValue(Math.round(to * (1 - Math.pow(1 - p, 3))));
        if (p < 1) raf = requestAnimationFrame(step);
      };
      raf = requestAnimationFrame(step);
    }, delay);
    return () => {
      window.clearTimeout(timer);
      cancelAnimationFrame(raf);
    };
  }, [to, ms, delay]);
  return value;
}

function duration(seconds: number) {
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

export function LessonResult({ result, lessonName, exerciseCount }: { result: Completion; lessonName: string; exerciseCount: number }) {
  const { locale, t } = useI18n();
  const r = t.result;
  const { score, me } = result;
  const xp = useCountUp(result.xpAwarded, 900, 700);
  const accuracy = useCountUp(score.accuracy, 900, 700);
  const [rolled, setRolled] = useState(false);
  const before = result.streakExtended ? me.streak - 1 : me.streak;

  useEffect(() => {
    sfx.win();
    const frame = requestAnimationFrame(() => setRolled(true));
    return () => cancelAnimationFrame(frame);
  }, []);

  const lines: [string, React.ReactNode][] = [
    ["b", `$ certdaily lesson run ${lessonName}`],
    ["g", `✓ ${r.exercises(exerciseCount)}`],
  ];
  if (score.mistakes > 0) lines.push(["a", `↻ ${r.mistakes(score.mistakes)}`]);
  lines.push([
    "g",
    result.streakExtended ? (
      <>
        ✓ {r.uptime}{" "}
        <span className={`uptime-roll ${rolled ? "go" : ""}`}>
          <span>
            <span>{before}d</span>
            <span>{me.streak}d</span>
          </span>
        </span>
      </>
    ) : (
      `✓ ${r.uptime} ${me.streak}d`
    ),
  ]);
  if (result.reward === "first") {
    lines.push(["a", `+${score.total} xp (${r.breakdown(score.base, score.perfectBonus, score.comboBonus)})`]);
  } else {
    lines.push(["a", `+${result.xpAwarded} xp (${result.reward === "review" ? r.review(score.total) : r.practice})`]);
  }

  return (
    <section className="lresult">
      <div>
        <span className="kicker">exit 0</span>
        <h1 style={{ marginTop: 10 }}>{score.mistakes === 0 ? r.perfect : r.done}</h1>
      </div>
      <div className="term">
        <div className="term-head">
          <i />
          <i />
          <i />
          <span>summary</span>
        </div>
        <div className="lbody">
          {lines.map(([c, content], i) => (
            <div key={i} className={c} style={{ animationDelay: `${0.15 + i * 0.18}s` }}>
              {content}
            </div>
          ))}
        </div>
      </div>
      <div className="rstats">
        <div className="stat">
          <b>{xp}</b>
          <span>{r.totalXp}</span>
        </div>
        <div className="stat">
          <b>{accuracy}%</b>
          <span>{r.accuracy}</span>
        </div>
        <div className="stat">
          <b>{duration(result.durationSeconds)}</b>
          <span>{r.time}</span>
        </div>
      </div>
      <Link href={`/${locale}/learn`} className="btn lg">
        <span>{r.continue}</span>
        <kbd>⏎</kbd>
      </Link>
    </section>
  );
}
