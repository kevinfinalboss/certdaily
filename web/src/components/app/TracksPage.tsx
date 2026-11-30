"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type { Track } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { chooseTrack, currentTrack, labsOf, progressOf, useChosenTrack } from "@/lib/tracks";
import { ApiDown } from "./panels";

const LEVELS = ["all", "beginner", "intermediate", "advanced"] as const;
type Level = (typeof LEVELS)[number];

export function TracksPage() {
  const { locale, t } = useI18n();
  const tr = t.tracks;
  const api = useApi();
  const router = useRouter();
  const tracks = useLoad(() => api.tracks(), api);
  const activity = useLoad(() => api.activity(), api);
  const labs = useLoad(() => api.labs(), api);
  const chosen = useChosenTrack();
  const [level, setLevel] = useState<Level>("all");

  const all = tracks.data ?? [];
  const current = tracks.data ? currentTrack(all, chosen, activity.data) : undefined;
  const visible = all.filter((x) => level === "all" || x.level === level);
  const groups: { key: "active" | "new" | "done"; title: string; items: Track[] }[] = [
    { key: "active", title: tr.inProgress, items: visible.filter((x) => progressOf(x).status === "active") },
    { key: "new", title: tr.notStarted, items: visible.filter((x) => progressOf(x).status === "new") },
    { key: "done", title: tr.completed, items: visible.filter((x) => progressOf(x).status === "done") },
  ];

  const go = (name: string) => {
    chooseTrack(name);
    router.push(`/${locale}/learn`);
  };

  return (
    <>
      <div className="page-title">
        <span className="kicker">tracks</span>
        <h1>{tr.title}</h1>
        <p>{tr.lede}</p>
      </div>
      {tracks.error && <ApiDown onRetry={tracks.reload} />}

      <div className="seg level-filter" role="group" aria-label={tr.levelLabel}>
        {LEVELS.map((l) => (
          <button key={l} type="button" aria-pressed={level === l} onClick={() => setLevel(l)}>
            {tr.levels[l]}
          </button>
        ))}
      </div>

      {tracks.data === null && !tracks.error && <p className="loading">{t.app.loading}</p>}
      {tracks.data && visible.length === 0 && <p className="notice">{tr.empty}</p>}

      {groups
        .filter((g) => g.items.length > 0)
        .map((g) => (
          <section key={g.key}>
            <h2 className="section-label">
              {g.title} · {g.items.length}
            </h2>
            <div className="track-grid">
              {g.items.map((track) => {
                const p = progressOf(track);
                const trackLabs = labsOf(track, labs.data?.labs);
                const isCurrent = current?.name === track.name;
                return (
                  <article key={track.name} className={`track-card ${isCurrent ? "current" : ""}`}>
                    <Link href={`/${locale}/tracks/${track.name}`} className="track-card-link">
                      <header>
                        <span className="mono">{track.name}</span>
                        {isCurrent && <span className="tag">{tr.currentTag}</span>}
                      </header>
                      <h3>{track.title}</h3>
                      {track.description && <p>{track.description}</p>}
                      <div className="meta">
                        <span>{tr.levels[track.level as Level] ?? track.level}</span>
                        <span>{tr.units(track.units.length)}</span>
                        <span>{tr.lessons(p.total)}</span>
                        {trackLabs.length > 0 && <span>{tr.labs(trackLabs.length)}</span>}
                      </div>
                      <div className="track-card-progress">
                        <span className="gauge" style={{ "--c": p.status === "done" ? "var(--run)" : "var(--accent)" } as React.CSSProperties}>
                          <i style={{ width: `${p.pct}%` }} />
                        </span>
                        <span className="mono">{p.pct}%</span>
                      </div>
                    </Link>
                    <div className="track-card-actions">
                      <button className={`btn sm ${p.status === "done" ? "ghost" : ""}`} onClick={() => go(track.name)}>
                        {p.status === "new" ? tr.start : p.status === "done" ? tr.review : tr.continue}
                      </button>
                    </div>
                  </article>
                );
              })}
            </div>
          </section>
        ))}
    </>
  );
}
