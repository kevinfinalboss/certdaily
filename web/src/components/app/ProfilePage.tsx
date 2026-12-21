"use client";

import { Suspense, useMemo } from "react";
import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { formatNumber, timeAgo } from "@/lib/format";
import { buildHeat } from "@/lib/heat";
import { useApi, useLoad } from "@/lib/useApi";
import { Heatmap } from "@/components/Heatmap";
import { LocaleSwitcher } from "@/components/LocaleSwitcher";
import { useAppData } from "./AppData";
import { ApiDown } from "./panels";
import { AccountPanel } from "./AccountPanel";
import { EmailPrefsPanel } from "./EmailPrefsPanel";

export function ProfilePage() {
  const { locale, t } = useI18n();
  const tag = localeTags[locale];
  const api = useApi();
  const { me } = useAppData();
  const activity = useLoad(() => api.activity(), api);
  const tracks = useLoad(() => api.tracks(), api);
  const p = t.profile;

  const levels = useMemo(
    () => (activity.data ? buildHeat(new Map(activity.data.days.map((d) => [d.date, d.xp]))) : null),
    [activity.data],
  );
  const certs = (tracks.data ?? []).filter((tr) => tr.certification);
  const lessonsPassed = (tracks.data ?? []).flatMap((tr) => tr.units.flatMap((u) => u.lessons)).filter((l) => l.completed).length;

  return (
    <>
      <div className="page-title">
        <span className="kicker">profile · {me ? (me.guest ? t.auth.guestTitle.toLowerCase() : me.name || me.email) : "…"}</span>
        <h1>{p.title}</h1>
        <p>{p.lede}</p>
      </div>
      <AccountPanel />
      <EmailPrefsPanel />
      <div className="profile-lang">
        <span className="mono">{t.language.label}</span>
        <Suspense fallback={null}>
          <LocaleSwitcher />
        </Suspense>
      </div>
      {activity.error && <ApiDown onRetry={activity.reload} />}
      <div className="stat-grid">
        <div className="stat">
          <b>{formatNumber(me?.xp ?? 0, tag)}</b>
          <span>{p.xp}</span>
        </div>
        <div className="stat">
          <b>{p.days(me?.streak ?? 0)}</b>
          <span>{p.uptime}</span>
        </div>
        <div className="stat">
          <b>{p.days(me?.longestStreak ?? 0)}</b>
          <span>{p.best}</span>
        </div>
        <div className="stat">
          <b>{lessonsPassed}</b>
          <span>{p.lessons}</span>
        </div>
      </div>
      {certs.length > 0 && (
        <section className="panel">
          <div className="panel-head">
            <h2>{t.cert.profileTitle}</h2>
          </div>
          <div className="panel-body cert-list">
            {certs.map((tr) => {
              const done = tr.units.filter((u) => u.lessons.length > 0 && u.lessons.every((l) => l.completed) && (!u.checkpoint || u.checkpoint.passed)).length;
              return (
                <Link key={tr.name} href={`/${locale}/tracks/${tr.name}`} className={`cert-row ${tr.certification!.earnedAt ? "earned" : ""}`}>
                  <b className="mono">{tr.certification!.code}</b>
                  <span>{tr.title}</span>
                  <span className="mono">
                    {tr.certification!.earnedAt
                      ? `✓ ${new Date(tr.certification!.earnedAt).toLocaleDateString(tag)}`
                      : t.cert.modules(done, tr.units.length)}
                  </span>
                </Link>
              );
            })}
          </div>
        </section>
      )}
      <div className="two-col">
        <section className="panel">
          <div className="panel-head">
            <h2>
              <span className="dot" style={{ "--c": "var(--run)" } as React.CSSProperties} />
              {p.heat}
            </h2>
            <span className="mono">{t.habit.last14}</span>
          </div>
          <div className="panel-body">
            {levels ? <Heatmap levels={levels} label={p.heat} /> : <p className="loading">{t.app.loading}</p>}
            <div className="heat-legend">
              <span>{t.habit.less}</span>
              <span>{t.habit.more}</span>
            </div>
          </div>
        </section>
        <section className="panel">
          <div className="panel-head">
            <h2>{p.recent}</h2>
            <span className="mono">tail -n 8</span>
          </div>
          <div className="panel-body">
            {activity.data?.recent.length === 0 && <p className="empty-state">{t.learn.noActivity}</p>}
            {activity.data && activity.data.recent.length > 0 && (
              <div className="table-scroll">
                <table className="top">
                  <tbody>
                    {activity.data.recent.map((e) => (
                      <tr key={`${e.kind}-${e.completedAt}`}>
                        <td className="wrap-cell">
                          <Link
                            href={
                              e.kind === "lab"
                                ? `/${locale}/labs`
                                : e.kind === "review"
                                  ? `/${locale}/review`
                                  : e.kind === "checkpoint"
                                    ? `/${locale}/tracks/${e.lesson.split("/")[0]}`
                                    : e.kind === "exam"
                                      ? `/${locale}/tracks/${e.lesson}`
                                    : `/${locale}/lesson/${e.lesson}`
                            }
                            style={{ textDecoration: "none" }}
                          >
                            {e.kind === "review" ? t.shift.title : e.title}
                          </Link>
                        </td>
                        <td className="num" style={{ color: "var(--run)" }}>
                          +{e.xp} xp
                        </td>
                        <td className="num" style={{ color: "var(--muted)" }}>
                          {timeAgo(e.completedAt, tag)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </section>
      </div>
    </>
  );
}
