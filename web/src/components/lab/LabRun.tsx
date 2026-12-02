"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ApiError, type LabSession, type Reward } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import { sfx } from "@/lib/sound";
import { useI18n } from "@/i18n/I18nProvider";
import { Icon } from "@/components/icons";
import { RichText } from "@/components/RichText";
import { LabTerminal } from "./LabTerminal";

const FAST = 1500;
const SLOW = 10000;

function clock(seconds: number) {
  const s = Math.max(0, seconds);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

function phaseColor(phase: string) {
  switch (phase) {
    case "Passed":
      return "var(--run)";
    case "Ready":
      return "var(--accent)";
    case "Failed":
    case "Expired":
      return "var(--fail)";
    default:
      return "var(--pend)";
  }
}

export function LabRun({ sessionId }: { sessionId: string }) {
  const { locale, t } = useI18n();
  const api = useApi();
  const router = useRouter();
  const [session, setSession] = useState<LabSession | null>(null);
  const [notFound, setNotFound] = useState(false);
  const [deadline, setDeadline] = useState<number | null>(null);
  const [now, setNow] = useState<number | null>(null);
  const [awarded, setAwarded] = useState<{ xp: number; reward: Reward } | null>(null);
  const [busy, setBusy] = useState<"check" | "end" | null>(null);
  const [terminalKey, setTerminalKey] = useState(0);
  const [pollNonce, setPollNonce] = useState(0);
  const [checkFailed, setCheckFailed] = useState(false);
  const lastPhase = useRef<string>("");

  const apply = useCallback((s: LabSession) => {
    setSession(s);
    setDeadline(Date.now() + s.secondsLeft * 1000);
    if (s.reward) setAwarded({ xp: s.xpAwarded ?? 0, reward: s.reward });
    if (lastPhase.current && lastPhase.current !== "Passed" && s.phase === "Passed") sfx.win();
    lastPhase.current = s.phase;
  }, []);

  useEffect(() => {
    let alive = true;
    let timer: number | undefined;
    const tick = () => {
      api
        .labSession(sessionId)
        .then((s) => {
          if (!alive) return;
          apply(s);
          if (s.phase === "Expired" || s.phase === "Failed") return;
          const fast = s.phase === "Pending" || s.phase === "Provisioning" || s.checking;
          timer = window.setTimeout(tick, fast ? FAST : SLOW);
        })
        .catch((e) => {
          if (!alive) return;
          // Only a 404 means the session is gone. A restarting API or a network
          // blip must not end the lab: keep asking, a little slower.
          if (e instanceof ApiError && (e.status === 404 || e.status === 403)) setNotFound(true);
          else timer = window.setTimeout(tick, SLOW);
        });
    };
    tick();
    return () => {
      alive = false;
      window.clearTimeout(timer);
    };
  }, [api, apply, sessionId, pollNonce]);

  useEffect(() => {
    const id = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, []);

  const check = async () => {
    if (!session || busy) return;
    setBusy("check");
    setCheckFailed(false);
    sfx.tap();
    try {
      apply(await api.checkLab(session.id));
      setPollNonce((n) => n + 1);
    } catch {
      setCheckFailed(true);
    } finally {
      setBusy(null);
    }
  };

  const end = async () => {
    if (!session || busy) return;
    setBusy("end");
    try {
      await api.endLab(session.id);
    } finally {
      router.push(`/${locale}/labs`);
    }
  };

  const secondsLeft = deadline !== null && now !== null ? Math.round((deadline - now) / 1000) : (session?.secondsLeft ?? 0);
  const phase = session?.phase ?? "Pending";
  const booting = phase === "Pending" || phase === "Provisioning";
  const usable = phase === "Ready" || phase === "Checking" || phase === "Passed";
  const over = phase === "Expired" || phase === "Failed";
  const checking = phase === "Checking" || session?.checking;
  const labsHref = `/${locale}/labs`;

  if (notFound) {
    return (
      <div className="lab-shell">
        <section className="lresult">
          <span className="kicker">exit 1</span>
          <h1>{t.lab.expiredTitle}</h1>
          <p className="sub">{t.lab.expiredText}</p>
          <Link className="btn" href={labsHref}>
            {t.lab.back}
          </Link>
        </section>
      </div>
    );
  }

  return (
    <div className="lab-shell">
      <header className="lab-top">
        <Link href={labsHref} className="icon-btn" aria-label={t.lab.back}>
          <Icon name="close" />
        </Link>
        <div className="lab-title">
          <span className="mono">lab · {session?.lab ?? sessionId}</span>
          <b>{session?.title ?? "…"}</b>
        </div>
        <span className="pill">
          <span className={`dot ${booting || checking ? "live" : ""}`} style={{ "--c": phaseColor(phase) } as React.CSSProperties} />
          {checking && phase !== "Passed" ? t.lab.phases.Checking : t.lab.phases[phase]}
        </span>
        {session && !over && (
          <span className={`pill lab-clock ${secondsLeft < 300 ? "low" : ""}`} title={t.lab.timeLeft}>
            {clock(secondsLeft)}
          </span>
        )}
      </header>

      <div className="lab-grid">
        <aside className="lab-side">
          {phase === "Passed" && (
            <div className="lab-banner ok" role="status">
              <b>{t.lab.passedTitle}</b>
              <span>{t.lab.passedText(awarded?.xp ?? null)}</span>
              {awarded && awarded.reward !== "first" && <span className="muted">{t.lab.reward[awarded.reward]}</span>}
              <span className="muted">{t.lab.keepExploring}</span>
            </div>
          )}
          {over && (
            <div className="lab-banner bad" role="status">
              <b>{phase === "Failed" ? t.lab.failedTitle : t.lab.expiredTitle}</b>
              <span>{phase === "Failed" ? t.lab.failedText : t.lab.expiredText}</span>
            </div>
          )}

          <section className="panel">
            <div className="panel-head">
              <h2>{t.lab.task}</h2>
              <span className="mono">{session ? `+${session.xp} xp` : ""}</span>
            </div>
            <div className="panel-body lab-instructions">
              {(session?.instructions ?? "").split(/\n\s*\n/).filter(Boolean).map((p, i) => (
                <p key={i}>
                  <RichText text={p} />
                </p>
              ))}
            </div>
          </section>

          <section className="panel">
            <div className="panel-head">
              <h2>{t.lab.checks}</h2>
              <span className="mono">
                {session?.checks.filter((c) => c.passed).length ?? 0}/{session?.checks.length ?? 0}
              </span>
            </div>
            <div className="panel-body lab-checks-list">
              {session?.checks.map((c) => (
                <div key={c.id} className={`lab-check ${c.passed === true ? "pass" : c.passed === false ? "fail" : ""} ${checking ? "running" : ""}`}>
                  <span className="st" aria-hidden="true">
                    {checking ? <i /> : c.passed === true ? <Icon name="check" /> : c.passed === false ? "✗" : "○"}
                  </span>
                  <span className="lab-check-text">
                    <span>{c.title}</span>
                    {c.passed === null && !checking && <small>{t.lab.notRun}</small>}
                  </span>
                </div>
              ))}
            </div>
          </section>

          {session && session.concepts.length > 0 && (
            <section className="panel">
              <div className="panel-head">
                <h2>{t.man.references}</h2>
              </div>
              <div className="panel-body lab-refs">
                {session.concepts.map((c) => (
                  // A new tab keeps the terminal session open.
                  <a key={c.name} href={`/${locale}/man/${c.name}`} target="_blank" rel="noreferrer">
                    <Icon name="book" />
                    <span>man {c.title}</span>
                    <span aria-hidden="true">↗</span>
                  </a>
                ))}
              </div>
            </section>
          )}

          <div className="lab-actions">
            <button className="btn" onClick={check} disabled={!usable || !!checking || busy !== null}>
              <span>{checking ? t.lab.checking : t.lab.check}</span>
            </button>
            {checkFailed && (
              <span className="lab-error" role="alert">
                {t.lab.checkFailed}
              </span>
            )}
            {session?.previewUrl && usable && (
              <a className="btn ghost" href={session.previewUrl} target="_blank" rel="noreferrer">
                {t.lab.preview} ↗
              </a>
            )}
            {!over && (
              <button className="btn ghost danger" onClick={end} disabled={busy !== null}>
                {busy === "end" ? t.lab.ending : t.lab.end}
              </button>
            )}
          </div>
        </aside>

        <main className="lab-main">
          {usable && session ? (
            <LabTerminal key={terminalKey} sessionId={session.id} onReconnect={() => setTerminalKey((k) => k + 1)} />
          ) : (
            <div className="term lab-boot">
              <div className="term-head">
                <i />
                <i />
                <i />
                <span>{t.lab.booting}</span>
              </div>
              <div className="lbody">
                <div className="b">$ certdaily lab start {session?.lab ?? ""}</div>
                {t.lab.bootSteps.map((step, i) => (
                  <div key={step} className={over ? "dim" : "boot-step"} style={{ animationDelay: `${i * 0.6}s` }}>
                    {over ? "✗" : "…"} {step}
                  </div>
                ))}
                {!over && (
                  <div>
                    <span className="cursor" />
                  </div>
                )}
              </div>
            </div>
          )}
        </main>
      </div>
    </div>
  );
}
