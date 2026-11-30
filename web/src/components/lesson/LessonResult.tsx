"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import type { Completion } from "@/lib/api";
import { FlameIcon } from "@/components/icons";
import { sfx } from "@/lib/sound";
import { useI18n } from "@/i18n/I18nProvider";

function useCountUp(to: number, ms: number, delay: number) {
  const [value, setValue] = useState(0);
  useEffect(() => {
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    let raf = 0;
    const timer = window.setTimeout(() => {
      const t0 = performance.now();
      const step = (t: number) => {
        const p = reduce ? 1 : Math.min(1, (t - t0) / ms);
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

function formatDuration(seconds: number) {
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

export function LessonResult({ result, subtitle }: { result: Completion; subtitle: string }) {
  const { locale, t } = useI18n();
  const { score, me } = result;
  const xp = useCountUp(score.total, 900, 450);
  const accuracy = useCountUp(score.accuracy, 900, 450);
  const [rolled, setRolled] = useState(false);
  const perfect = score.mistakes === 0;
  const before = result.streakExtended ? me.streak - 1 : me.streak;

  useEffect(() => {
    sfx.win();
    const frame = requestAnimationFrame(() => setRolled(true));
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return () => cancelAnimationFrame(frame);

    const colors = ["#4C5BF5", "#1FAE6C", "#F4A20A", "#FF6A1A", "#EC4C61"];
    let second: number | undefined;
    import("canvas-confetti").then(({ default: confetti }) => {
      confetti({ particleCount: 110, spread: 75, origin: { y: 0.35 }, colors });
      second = window.setTimeout(() => {
        confetti({ particleCount: 60, angle: 60, spread: 60, origin: { x: 0, y: 0.6 }, colors });
        confetti({ particleCount: 60, angle: 120, spread: 60, origin: { x: 1, y: 0.6 }, colors });
      }, 280);
    });
    return () => {
      cancelAnimationFrame(frame);
      window.clearTimeout(second);
    };
  }, []);

  return (
    <section className="result">
      <div className="streak-big" aria-label={t.result.streak(me.streak)}>
        <FlameIcon />
        <span className="odo">
          {result.streakExtended ? (
            <span className={`odo-roll ${rolled ? "go" : ""}`}>
              <span>{before}</span>
              <span>{me.streak}</span>
            </span>
          ) : (
            <span>{me.streak}</span>
          )}
        </span>
      </div>
      <h1>{perfect ? t.result.perfect : t.result.done}</h1>
      <p className="sub">
        {subtitle} · {t.result.streak(me.streak)}
      </p>
      <div className="stats">
        <div className="stat">
          <div className="stat-label">{t.result.totalXp}</div>
          <div className="stat-val">{xp}</div>
        </div>
        <div className="stat">
          <div className="stat-label">{t.result.accuracy}</div>
          <div className="stat-val">{accuracy}%</div>
        </div>
        <div className="stat">
          <div className="stat-label">{t.result.time}</div>
          <div className="stat-val">{formatDuration(result.durationSeconds)}</div>
        </div>
      </div>
      <div className="bonus">
        <span>{t.result.bonusExercises(score.base)}</span>
        {score.perfectBonus > 0 && <span>{t.result.bonusPerfect(score.perfectBonus)}</span>}
        {score.comboBonus > 0 && <span>{t.result.bonusCombo(score.comboBonus, score.maxCombo)}</span>}
      </div>
      <Link href={`/${locale}/learn`} className="btn ok">
        {t.result.continue}
      </Link>
    </section>
  );
}
