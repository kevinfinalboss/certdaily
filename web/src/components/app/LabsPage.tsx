"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ApiError, type LabSession } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { ApiDown } from "./panels";
import { useAppData } from "./AppData";

export function LabsPage() {
  const { locale, t } = useI18n();
  const p = t.labsPage;
  const api = useApi();
  const router = useRouter();
  const { me } = useAppData();
  const login = `/${locale}/login?next=${encodeURIComponent(`/${locale}/labs`)}`;
  const labs = useLoad(() => api.labs(), api);
  const [starting, setStarting] = useState<string | null>(null);
  const [busy, setBusy] = useState<LabSession | null>(null);
  const [full, setFull] = useState(false);

  // With cacheComponents, Next keeps this page in a hidden <Activity> after
  // start() navigates to the lab, state included. Coming back would show the
  // old "starting" state and every Start button disabled, so clear it when the
  // page is hidden.
  useEffect(
    () => () => {
      setStarting(null);
      setBusy(null);
      setFull(false);
    },
    [],
  );

  const active = labs.data?.active ?? null;
  const published = new Set(labs.data?.labs.map((l) => l.name));
  const upcoming = p.items.filter((i) => !published.has(i.slug));

  const start = async (name: string) => {
    setStarting(name);
    setBusy(null);
    setFull(false);
    try {
      const session = await api.startLab(name);
      router.push(`/${locale}/lab/${session.id}`);
    } catch (e) {
      if (e instanceof ApiError && e.status === 409 && e.body.active) setBusy(e.body.active as LabSession);
      if (e instanceof ApiError && e.body.code === "labs_full") setFull(true);
      if (e instanceof ApiError && e.body.code === "account_required") {
        router.push(login);
        return;
      }
      setStarting(null);
    }
  };

  const running = busy ?? active;

  return (
    <>
      <div className="page-title">
        <span className="kicker">labs</span>
        <h1>{p.title}</h1>
        <p>{p.lede}</p>
      </div>
      {labs.error && <ApiDown onRetry={labs.reload} />}
      {full && (
        <div className="notice" role="status">
          <span className="dot" style={{ "--c": "var(--pend)" } as React.CSSProperties} />
          <span>{p.labsFull}</span>
        </div>
      )}
      {me?.guest && (
        <div className="notice">
          <span className="dot" style={{ "--c": "var(--accent)" } as React.CSSProperties} />
          <span>
            {t.auth.labsNeedAccount} <Link href={login}>{t.auth.createAccount}</Link>
          </span>
        </div>
      )}
      {running && (
        <div className="notice running" role="status">
          <span className="dot live" style={{ "--c": "var(--run)" } as React.CSSProperties} />
          <div className="empty-state">
            <b style={{ color: "var(--ink)" }}>{p.activeTitle}</b>
            <span>{busy ? p.busy : p.activeText(running.title, Math.ceil(running.secondsLeft / 60))}</span>
            <Link className="btn sm" href={`/${locale}/lab/${running.id}`}>
              {p.resume}
            </Link>
          </div>
        </div>
      )}

      {labs.data === null && !labs.error && <p className="loading">{t.app.loading}</p>}
      {labs.data && (
        <>
          <h2 className="section-label">{p.available}</h2>
          {labs.data.labs.length === 0 && <p className="notice">{p.empty}</p>}
          <div className="lab-list">
            {labs.data.labs.map((lab) => {
              const isActive = active?.lab === lab.name;
              return (
                <article key={lab.name} className="lab-card live">
                  <div className="term-head">
                    <i />
                    <i />
                    <i />
                    <span>lab · {lab.name}</span>
                  </div>
                  <div className="lab-card-body">
                    <h2>{lab.title}</h2>
                    {lab.summary && <p>{lab.summary}</p>}
                    <div className="meta">
                      {lab.track && <span>{lab.track}</span>}
                      <span>{p.minutes(lab.minutes)}</span>
                      <span style={{ color: "var(--pend)" }}>{p.xp(lab.xp)}</span>
                      {lab.passed && <span style={{ color: "var(--run)" }}>✓ {p.passed}</span>}
                    </div>
                    <div>
                      {isActive && active ? (
                        <Link className="btn sm" href={`/${locale}/lab/${active.id}`}>
                          {p.resume}
                        </Link>
                      ) : (
                        <button className="btn sm" onClick={() => start(lab.name)} disabled={starting !== null}>
                          {starting === lab.name ? t.app.loading : p.start}
                        </button>
                      )}
                    </div>
                  </div>
                </article>
              );
            })}
          </div>

          {upcoming.length > 0 && (
            <>
              <h2 className="section-label">{p.upcoming}</h2>
              <div className="lab-list">
                {upcoming.map((lab) => (
                  <article key={lab.slug} className="lab-card">
                    <div className="term-head">
                      <i />
                      <i />
                      <i />
                      <span>lab · {lab.slug}</span>
                    </div>
                    <div className="lab-card-body">
                      <h2>{lab.title}</h2>
                      <p>{lab.text}</p>
                      <div className="meta">
                        <span>{lab.track}</span>
                        <span>{p.minutes(lab.minutes)}</span>
                        <span style={{ color: "var(--pend)" }}>● {p.queued}</span>
                      </div>
                    </div>
                  </article>
                ))}
              </div>
            </>
          )}
        </>
      )}
    </>
  );
}
