"use client";

import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { timeAgo } from "@/lib/format";
import { useApi, useLoad } from "@/lib/useApi";
import { Icon } from "@/components/icons";
import { ApiDown } from "./panels";
import { ShiftCard } from "./ShiftCard";

export function ReviewPage() {
  const { locale, t } = useI18n();
  const api = useApi();
  const tracks = useLoad(() => api.tracks(), api);
  const activity = useLoad(() => api.activity(), api);
  const when = new Map<string, string>();
  for (const e of activity.data?.recent ?? []) if (!when.has(e.lesson)) when.set(e.lesson, e.completedAt);

  const done = (tracks.data ?? []).flatMap((track) =>
    track.units.flatMap((u) => u.lessons.filter((l) => l.completed).map((l) => ({ ...l, track: track.title, unit: u.title }))),
  );

  return (
    <>
      <div className="page-title">
        <span className="kicker">review</span>
        <h1>{t.review.title}</h1>
        <p>{t.review.lede}</p>
      </div>
      <ShiftCard />
      {done.length > 0 && <h2 className="section-label">{t.review.lessons}</h2>}
      {tracks.error && <ApiDown onRetry={tracks.reload} />}
      {!tracks.error && tracks.data === null && <p className="loading">{t.app.loading}</p>}
      {tracks.data && done.length === 0 && (
        <div className="notice">
          <span className="dot" style={{ "--c": "var(--pend)" } as React.CSSProperties} />
          <div className="empty-state">
            <span>{t.review.empty}</span>
            <Link className="btn sm" href={`/${locale}/learn`}>
              {t.review.goLearn}
            </Link>
          </div>
        </div>
      )}
      {done.length > 0 && (
        <div className="jobs">
          {done.map((l) => {
            const at = when.get(l.name);
            return (
              <Link key={l.name} href={`/${locale}/lesson/${l.name}`} className="job passed">
                <span className="st">
                  <Icon name="review" />
                </span>
                <span className="name">
                  <b>{l.title}</b>
                  <span>
                    {l.track} · {l.unit} · {t.learn.exercises(l.exerciseCount)}
                  </span>
                </span>
                <span className="right">
                  {at ? `${t.review.lastRun} ${timeAgo(at, localeTags[locale])}` : t.review.lastRun} · {t.learn.practice}
                </span>
              </Link>
            );
          })}
        </div>
      )}
    </>
  );
}
