"use client";

import { useEffect } from "react";
import Link from "next/link";
import type { CheckpointResult } from "@/lib/api";
import { sfx } from "@/lib/sound";
import { useI18n } from "@/i18n/I18nProvider";

/** How a module checkpoint went: passed, which unlocks the next module, or not yet. */
export function CheckpointResultView({
  result,
  module,
  trackHref,
  onRetry,
}: {
  result: CheckpointResult;
  module: string;
  trackHref: string;
  onRetry: () => void;
}) {
  const { t } = useI18n();
  const c = t.checkpoint;
  const pct = result.total ? Math.round((result.correct / result.total) * 100) : 0;

  useEffect(() => {
    if (result.passed) sfx.win();
    else sfx.bad();
  }, [result.passed]);

  const lines: [string, string][] = [
    ["b", `$ certdaily checkpoint run ${module}`],
    [result.passed ? "g" : "r", `${result.passed ? "✓" : "✗"} ${c.score(result.correct, result.total)} (${pct}%)`],
    ["a", c.need(result.passPercent)],
  ];
  if (result.passed) {
    lines.push(["g", `✓ ${c.unlocked}`]);
    lines.push(["a", result.xpAwarded > 0 ? c.xp(result.xpAwarded) : c.noXp]);
  }

  return (
    <section className="lresult">
      <div>
        <span className="kicker">{result.passed ? "exit 0" : "exit 1"}</span>
        <h1 style={{ marginTop: 10 }}>{result.passed ? c.passedTitle : c.failedTitle}</h1>
      </div>
      {!result.passed && <p className="sub">{c.retry}</p>}
      <div className="term">
        <div className="term-head">
          <i />
          <i />
          <i />
          <span>checkpoint</span>
        </div>
        <div className="lbody">
          {lines.map(([cls, text], i) => (
            <div key={i} className={cls} style={{ animationDelay: `${0.15 + i * 0.18}s` }}>
              {text}
            </div>
          ))}
        </div>
      </div>
      <div className="rstats">
        <div className="stat">
          <b>{pct}%</b>
          <span>{t.result.accuracy}</span>
        </div>
        <div className="stat">
          <b>
            {Math.floor(result.durationSeconds / 60)}:{String(result.durationSeconds % 60).padStart(2, "0")}
          </b>
          <span>{t.result.time}</span>
        </div>
      </div>
      <div style={{ display: "flex", gap: 12, flexWrap: "wrap", justifyContent: "center" }}>
        {!result.passed && (
          <button className="btn ghost lg" onClick={onRetry}>
            {c.tryAgain}
          </button>
        )}
        <Link href={trackHref} className="btn lg">
          <span>{c.back}</span>
          <kbd>⏎</kbd>
        </Link>
      </div>
    </section>
  );
}
