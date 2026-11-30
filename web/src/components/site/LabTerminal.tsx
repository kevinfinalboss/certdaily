"use client";

import { useEffect, useRef, useState } from "react";
import { useI18n } from "@/i18n/I18nProvider";
import { Icon } from "@/components/icons";

const LINES: [string, string][] = [
  ["b", "$ kubectl get deploy web"],
  ["dim", "NAME   READY   UP-TO-DATE   AVAILABLE"],
  ["", "web    1/1     1            1"],
  ["b", "$ kubectl scale deploy web --replicas=3"],
  ["", "deployment.apps/web scaled"],
  ["b", "$ kubectl get pods -l app=web"],
  ["dim", "NAME                  READY   STATUS"],
  ["", "web-7d4b9c-2xkqp      1/1     Running"],
  ["", "web-7d4b9c-9mzvt      1/1     Running"],
  ["", "web-7d4b9c-tq8hw      1/1     Running"],
];
const CHECK_AT = [3, 5, 10];
const TIMES = ["0.4s", "1.1s", "3.8s"];

export function LabTerminal() {
  const { t } = useI18n();
  const [shown, setShown] = useState(LINES.length);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    let timer = 0;
    let started = false;
    const play = (n: number) => {
      setShown(n);
      const done = n >= LINES.length;
      const delay = done ? 4500 : LINES[n - 1]?.[0] === "b" ? 850 : 220;
      timer = window.setTimeout(() => play(done ? 1 : n + 1), delay);
    };
    const io = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && !started) {
          started = true;
          timer = window.setTimeout(() => play(1), 250);
        }
      },
      { threshold: 0.4 },
    );
    io.observe(el);
    return () => {
      io.disconnect();
      window.clearTimeout(timer);
    };
  }, []);

  return (
    <div className="term" ref={ref}>
      <div className="term-head">
        <i />
        <i />
        <i />
        <span>lab · scale-the-web-tier</span>
        <b>28:41</b>
      </div>
      <div className="lab-body">
        {LINES.slice(0, shown).map(([c, line], i) => (
          <div key={i} className={c}>
            {line}
          </div>
        ))}
        <div>
          <span className="b">$ </span>
          <span className="cursor" />
        </div>
      </div>
      <div className="lab-checks">
        {t.labs.checks.map((label, i) => (
          <div key={label} className={`chk ${shown >= CHECK_AT[i] ? "done" : ""}`}>
            <span className="st">
              <i />
              <Icon name="check" />
            </span>
            <span>{label}</span>
            <span className="time">{TIMES[i]}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
