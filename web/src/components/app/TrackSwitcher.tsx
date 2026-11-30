"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import type { Track } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { chooseTrack, progressOf } from "@/lib/tracks";

export function TrackSwitcher({ tracks, current }: { tracks: Track[]; current: Track }) {
  const { locale, t } = useI18n();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent | KeyboardEvent) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !ref.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", close);
    document.addEventListener("keydown", close);
    return () => {
      document.removeEventListener("mousedown", close);
      document.removeEventListener("keydown", close);
    };
  }, [open]);

  const rank = { active: 0, new: 1, done: 2 } as const;
  const sorted = [...tracks].sort((a, b) => {
    if (a.name === current.name) return -1;
    if (b.name === current.name) return 1;
    return rank[progressOf(a).status] - rank[progressOf(b).status];
  });

  return (
    <div className="switcher" ref={ref}>
      <button className="switcher-btn" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
        <span className="mono">{t.tracks.current}</span>
        <b>{current.title}</b>
        <span className="chev" aria-hidden="true">
          ▾
        </span>
      </button>
      {open && (
        <div className="switcher-menu" role="menu">
          <span className="switcher-label">{t.tracks.yourTracks}</span>
          {sorted.map((tr) => {
            const p = progressOf(tr);
            return (
              <button
                key={tr.name}
                role="menuitemradio"
                aria-checked={tr.name === current.name}
                className="switcher-item"
                onClick={() => {
                  chooseTrack(tr.name);
                  setOpen(false);
                }}
              >
                <span className="switcher-item-title">
                  <b>{tr.title}</b>
                  <span className="mono">
                    {p.passed}/{p.total}
                  </span>
                </span>
                <span className="gauge" style={{ "--c": p.status === "done" ? "var(--run)" : "var(--accent)" } as React.CSSProperties}>
                  <i style={{ width: `${p.pct}%` }} />
                </span>
              </button>
            );
          })}
          <Link className="switcher-all" href={`/${locale}/tracks`} onClick={() => setOpen(false)}>
            {t.tracks.browse} →
          </Link>
        </div>
      )}
    </div>
  );
}
