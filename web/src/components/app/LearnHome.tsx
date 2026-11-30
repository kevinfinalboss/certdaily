"use client";

import Link from "next/link";
import type { Activity, Track } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { timeAgo } from "@/lib/format";
import { useApi, useLoad } from "@/lib/useApi";
import { Icon } from "@/components/icons";
import { useAppData } from "./AppData";
import { ActivityPanel, ApiDown, BoardPanel, DailyJobsPanel, TodayPanel, UpsellPanel } from "./panels";

function lastPassed(activity: Activity | null) {
  const map = new Map<string, string>();
  for (const e of activity?.recent ?? []) if (!map.has(e.lesson)) map.set(e.lesson, e.completedAt);
  return map;
}

function TrackPipeline({ track, activity }: { track: Track; activity: Activity | null }) {
  const { locale, t } = useI18n();
  const tag = localeTags[locale];
  const lessons = track.units.flatMap((u) => u.lessons);
  const passed = lessons.filter((l) => l.completed).length;
  const next = lessons.find((l) => !l.completed)?.name;
  const when = lastPassed(activity);
  const pct = lessons.length ? Math.round((passed / lessons.length) * 100) : 0;

  return (
    <section>
      <div className="crumbs">
        <span>tracks</span>
        <span>/</span>
        <b>{track.name}</b>
      </div>
      <div className="track-title">
        <div>
          <h1>{track.title}</h1>
          {track.description && <p>{track.description}</p>}
        </div>
        <div className="track-progress">
          <div className="bar">
            <i style={{ width: `${pct}%` }} />
          </div>
          <span>
            {passed}/{lessons.length} {t.learn.jobsPassed}
          </span>
        </div>
      </div>

      {track.units.map((unit, ui) => {
        const unitPassed = unit.lessons.filter((l) => l.completed).length;
        const done = unit.lessons.length > 0 && unitPassed === unit.lessons.length;
        const active = unit.lessons.some((l) => l.name === next);
        return (
          <div key={unit.id} className={`stage ${done ? "done" : active ? "active" : ""}`}>
            <div className="stage-head">
              <span className="sdot">{done ? "✓" : ui + 1}</span>
              <h2>{unit.title}</h2>
              <span className="mono">
                {t.learn.stage(ui + 1)} · {unitPassed}/{unit.lessons.length}
              </span>
            </div>
            {unit.description && <p className="stage-desc">{unit.description}</p>}
            <div className="jobs">
              {unit.lessons.map((lesson) => {
                const href = `/${locale}/lesson/${lesson.name}`;
                const meta = (
                  <span className="name">
                    <b>{lesson.title}</b>
                    <span>
                      {lesson.name} · {t.learn.exercises(lesson.exerciseCount)}
                    </span>
                  </span>
                );
                if (lesson.completed) {
                  const at = when.get(lesson.name);
                  return (
                    <Link key={lesson.name} href={href} className="job passed">
                      <span className="st">
                        <Icon name="check" />
                      </span>
                      {meta}
                      <span className="right">✓ {at ? timeAgo(at, tag) : t.learn.passed}</span>
                    </Link>
                  );
                }
                if (lesson.name === next) {
                  return (
                    <Link key={lesson.name} href={href} className="job ready">
                      <span className="st">
                        <Icon name="play" />
                      </span>
                      {meta}
                      <span className="right">
                        <span className="btn sm">
                          <span>{t.learn.run}</span>
                          <kbd>⏎</kbd>
                        </span>
                      </span>
                    </Link>
                  );
                }
                return (
                  <div key={lesson.name} className="job queued" aria-disabled="true">
                    <span className="st">
                      <Icon name="lock" />
                    </span>
                    {meta}
                    <span className="right">{t.learn.queued}</span>
                  </div>
                );
              })}
              <div className={`job release ${done ? "passed" : "queued"}`}>
                <span className="st">
                  <Icon name={done ? "check" : "tag"} />
                </span>
                <span className="name">
                  <b>
                    release {track.name}-{unit.id} v1.0
                  </b>
                  <span>git tag v1.0</span>
                </span>
                <span className="right">{done ? `✓ ${t.learn.passed}` : t.learn.queued}</span>
              </div>
            </div>
          </div>
        );
      })}
    </section>
  );
}

export function LearnHome() {
  const { t } = useI18n();
  const api = useApi();
  const { me, reloadMe } = useAppData();
  const tracks = useLoad(() => api.tracks(), api);
  const activity = useLoad(() => api.activity(), api);
  const board = useLoad(() => api.leaderboard(), api);

  return (
    <div className="app-grid">
      <main>
        {tracks.error && (
          <ApiDown
            onRetry={() => {
              tracks.reload();
              activity.reload();
              board.reload();
              reloadMe();
            }}
          />
        )}
        {!tracks.error && tracks.data === null && <p className="loading">{t.app.loading}</p>}
        {tracks.data?.length === 0 && <p className="notice">{t.learn.empty}</p>}
        {tracks.data?.map((track) => (
          <TrackPipeline key={track.name} track={track} activity={activity.data} />
        ))}
      </main>
      <aside className="side-col" aria-label={t.learn.today}>
        <TodayPanel me={me} />
        <DailyJobsPanel me={me} />
        <BoardPanel board={board.data} />
        <ActivityPanel activity={activity.data} />
        <UpsellPanel />
      </aside>
    </div>
  );
}
