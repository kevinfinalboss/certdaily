"use client";

import Link from "next/link";
import type { Activity, Leaderboard, Me } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { logTime } from "@/lib/format";
import { LeaderboardTable } from "@/components/LeaderboardTable";

export function TodayPanel({ me }: { me: Me | null }) {
  const { t } = useI18n();
  const xp = me?.today?.xp ?? 0;
  const goal = me?.today?.goalXp ?? 30;
  const pct = Math.min(100, Math.round((xp / goal) * 100));
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>
          <span className={`dot ${pct >= 100 ? "" : "live"}`} style={{ "--c": pct >= 100 ? "var(--run)" : "var(--pend)" } as React.CSSProperties} />
          {t.learn.today}
        </h2>
        <span className="mono">slo {pct}%</span>
      </div>
      <div className="panel-body slo">
        <div className="slo-row">
          <header>
            <b>{t.learn.sloLabel}</b>
            <span>{t.learn.sloValue(xp, goal)}</span>
          </header>
          <div className="gauge" style={{ "--c": pct >= 100 ? "var(--run)" : "var(--pend)" } as React.CSSProperties}>
            <i style={{ width: `${pct}%` }} />
          </div>
        </div>
        <div className="slo-row">
          <header>
            <b>{t.app.budget}</b>
            <span>{t.learn.budgetValue}</span>
          </header>
          <div className="segments">
            {Array.from({ length: 5 }, (_, i) => (
              <i key={i} />
            ))}
          </div>
        </div>
        <div className="slo-row">
          <header>
            <b>{t.app.uptime}</b>
            <span>{t.learn.uptimeValue(me?.streak ?? 0, me?.longestStreak ?? 0)}</span>
          </header>
        </div>
      </div>
    </section>
  );
}

export function DailyJobsPanel({ me }: { me: Me | null }) {
  const { t } = useI18n();
  const goal = me?.today?.goalXp ?? 30;
  const rows = [
    { name: t.learn.jobsList.xp(goal), cur: Math.min(me?.today?.xp ?? 0, goal), max: goal, color: "var(--pend)" },
    { name: t.learn.jobsList.lessons, cur: Math.min(me?.today?.lessons ?? 0, 2), max: 2, color: "var(--accent)" },
  ];
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t.learn.jobs}</h2>
        <span className="mono">0 0 * * *</span>
      </div>
      <div className="panel-body cron">
        {rows.map((r) => (
          <div key={r.name} className={`cron-row ${r.cur >= r.max ? "done" : ""}`}>
            <b>{r.name}</b>
            <span className="mono">
              {r.cur}/{r.max}
            </span>
            <div className="gauge" style={{ "--c": r.color } as React.CSSProperties}>
              <i style={{ width: `${(r.cur / r.max) * 100}%` }} />
            </div>
          </div>
        ))}
        <div className={`cron-row ${(me?.today?.labs ?? 0) >= 1 ? "done" : ""}`}>
          <b>{t.learn.jobsList.lab}</b>
          <span className="mono">{Math.min(me?.today?.labs ?? 0, 1)}/1</span>
          <div className="gauge" style={{ "--c": "var(--run)" } as React.CSSProperties}>
            <i style={{ width: `${Math.min(me?.today?.labs ?? 0, 1) * 100}%` }} />
          </div>
        </div>
      </div>
    </section>
  );
}

export function BoardPanel({ board }: { board: Leaderboard | null }) {
  const { locale, t } = useI18n();
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t.learn.board}</h2>
        <Link href={`/${locale}/leaderboard`}>{t.learn.viewAll}</Link>
      </div>
      <div className="panel-body">
        {board === null ? (
          <p className="loading">{t.app.loading}</p>
        ) : board.entries.length === 0 ? (
          <p className="empty-state">{t.leaderboardPage.empty}</p>
        ) : (
          <LeaderboardTable rows={board.entries.slice(0, 6)} t={t} promotionAfter={5} />
        )}
      </div>
    </section>
  );
}

export function ActivityPanel({ activity }: { activity: Activity | null }) {
  const { locale, t } = useI18n();
  const tag = localeTags[locale];
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t.learn.activity}</h2>
        <span className="mono">tail -f</span>
      </div>
      <div className="panel-body">
        {activity === null ? (
          <p className="loading">{t.app.loading}</p>
        ) : activity.recent.length === 0 ? (
          <p className="empty-state">{t.learn.noActivity}</p>
        ) : (
          <div className="logs">
            {activity.recent.slice(0, 6).map((e) => (
              <div key={`${e.kind}-${e.completedAt}`}>
                <span className="t">{logTime(e.completedAt, tag)}</span>
                <span className="lvl-ok">OK</span>
                <span title={e.title}>{e.kind === "lab" ? t.learn.labPassed(e.title, e.xp) : e.kind === "review" ? t.learn.shiftDone(e.xp) : t.learn.lessonPassed(e.title, e.xp)}</span>
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}

export function UpsellPanel() {
  const { locale, t } = useI18n();
  return (
    <section className="upsell">
      <span className="mono">$ certdaily upgrade --plan pro</span>
      <h2>{t.learn.upsellTitle}</h2>
      <p>{t.learn.upsellText}</p>
      <Link className="btn" href={`/${locale}/pricing`}>
        <span>{t.learn.upsellCta}</span>
        <kbd>⏎</kbd>
      </Link>
    </section>
  );
}

export function ApiDown({ onRetry }: { onRetry: () => void }) {
  const { t } = useI18n();
  return (
    <div className="notice" role="alert">
      <span className="dot" style={{ "--c": "var(--fail)" } as React.CSSProperties} />
      <div className="empty-state">
        <span>{t.app.apiDown}</span>
        <button className="btn ghost sm" onClick={onRetry}>
          {t.app.retry}
        </button>
      </div>
    </div>
  );
}
