"use client";

import { useI18n } from "@/i18n/I18nProvider";

export function LabsPage() {
  const { t } = useI18n();
  const p = t.labsPage;
  return (
    <>
      <div className="page-title">
        <span className="kicker">labs</span>
        <h1>{p.title}</h1>
        <p>{p.lede}</p>
      </div>
      <div className="notice">
        <span className="dot live" style={{ "--c": "var(--pend)" } as React.CSSProperties} />
        <span>{p.notice}</span>
      </div>
      <div className="lab-list">
        {p.items.map((lab) => (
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
                <span>~{lab.minutes} min</span>
                <span style={{ color: "var(--pend)" }}>● {p.queued}</span>
              </div>
            </div>
          </article>
        ))}
      </div>
    </>
  );
}
