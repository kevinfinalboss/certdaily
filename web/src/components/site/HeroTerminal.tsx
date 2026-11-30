"use client";

import { useState } from "react";
import { useI18n } from "@/i18n/I18nProvider";
import { sfx } from "@/lib/sound";

type State = "idle" | "ok" | "bad";

function Budget({ left }: { left: number }) {
  return (
    <span className="budget" aria-label={`${left}/5`}>
      {Array.from({ length: 5 }, (_, i) => (
        <i key={i} className={i < left ? "" : "spent"} />
      ))}
    </span>
  );
}

export function HeroTerminal() {
  const { t } = useI18n();
  const h = t.hero;
  const [q, setQ] = useState(0);
  const [pick, setPick] = useState<number | null>(null);
  const [state, setState] = useState<State>("idle");
  const [xp, setXp] = useState(120);
  const [budget, setBudget] = useState(5);

  const demo = h.demos[q];
  const out: [string, string][] = [];
  if (state !== "idle" && pick !== null) {
    out.push(...demo.out[demo.keys[pick]]);
    if (state === "ok") out.push(["g", `✓ ${h.passed} · +10 xp`], ["dim", `# ${demo.why}`]);
    else out.push(["r", `✗ ${h.failed} · ${h.budgetSpent}`], ["dim", `# ${h.hint}: ${demo.before} ${demo.keys[demo.answer]} ${demo.after}`]);
  }

  const choose = (i: number) => {
    if (state !== "idle") return;
    sfx.tap();
    setPick(i);
  };

  const run = () => {
    if (state === "idle") {
      if (pick === null) return;
      const ok = pick === demo.answer;
      setState(ok ? "ok" : "bad");
      if (ok) {
        sfx.ok();
        setXp((x) => x + 10);
      } else {
        sfx.bad();
        setBudget((b) => Math.max(0, b - 1));
      }
      return;
    }
    if (state === "ok") {
      const nextQ = (q + 1) % h.demos.length;
      setQ(nextQ);
      if (nextQ === 0) setBudget(5);
    }
    setState("idle");
    setPick(null);
  };

  const slotClass = state === "idle" ? (pick === null ? "empty" : "filled") : state;

  return (
    <div>
      <div
        className="term lesson-term"
        onKeyDown={(e) => {
          const n = Number.parseInt(e.key, 10);
          if (n >= 1 && n <= demo.keys.length) {
            e.preventDefault();
            choose(n - 1);
          } else if (e.key === "Enter" && (state !== "idle" || pick !== null)) {
            e.preventDefault();
            run();
          }
        }}
      >
        <div className="term-head">
          <i />
          <i />
          <i />
          <span>lesson · {demo.name}</span>
          <b>
            {q + 1}/{h.demos.length}
          </b>
        </div>
        <div className="lt-body" aria-live="polite">
          <div className="lt-line dim">{demo.comment}</div>
          <div className="lt-line lt-cmd">
            <span className="g">$</span> {demo.before}{" "}
            <button
              className={`slot ${slotClass}`}
              aria-label={h.blank}
              onClick={() => state === "idle" && setPick(null)}
            >
              {pick === null ? "" : demo.keys[pick]}
            </button>{" "}
            {demo.after}
          </div>
          <div className="lt-out">
            {out.map(([c, line], i) => (
              <div key={`${q}-${i}`} className={`lt-line ${c}`} style={{ animationDelay: `${i * 0.12}s` }}>
                {line}
              </div>
            ))}
          </div>
          {state !== "idle" && (
            <div className="lt-line">
              <span className="g">$</span> <span className="cursor" />
            </div>
          )}
        </div>
        <div className="lt-keys">
          {state === "idle" &&
            demo.keys.map((k, i) => (
              <button key={k} className={`keycap ${pick === i ? "used" : ""}`} onClick={() => choose(i)}>
                <small>{i + 1}</small>
                {k}
              </button>
            ))}
        </div>
        <div className="lt-actions">
          <button className="btn" onClick={run} disabled={state === "idle" && pick === null}>
            <span>{state === "idle" ? h.run : state === "ok" ? h.next : h.retry}</span>
            <kbd>⏎</kbd>
          </button>
        </div>
        <div className="statusline">
          <span className={`mode ${state === "idle" ? "" : state}`}>{state === "ok" ? "PASS" : state === "bad" ? "FAIL" : "LESSON"}</span>
          <span>
            {h.uptime} <b>12d</b>
          </span>
          <span>
            {h.budget} <Budget left={budget} />
          </span>
          <span>
            xp <b className="xp-num">{xp}</b>
          </span>
        </div>
      </div>
      <p className="term-caption">{h.caption}</p>
    </div>
  );
}
