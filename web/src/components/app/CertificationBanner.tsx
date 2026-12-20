"use client";

import type { Track } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";

/** What exam a certification track prepares for, how far the learner is, and when they finished. */
export function CertificationBanner({ track }: { track: Track }) {
  const { locale, t } = useI18n();
  const c = track.certification!;
  const done = track.units.filter((u) => u.lessons.length > 0 && u.lessons.every((l) => l.completed) && (!u.checkpoint || u.checkpoint.passed)).length;
  const earned = c.earnedAt ? new Date(c.earnedAt).toLocaleDateString(localeTags[locale], { dateStyle: "long" }) : null;
  return (
    <div className={`cert-banner ${earned ? "earned" : ""}`}>
      <div className="cert-id">
        <span className="kicker">{t.cert.kicker}</span>
        <b>{c.code}</b>
        <span>{c.issuer}</span>
      </div>
      <div className="cert-meta">
        <span className="mono">{t.cert.modules(done, track.units.length)}</span>
        {c.guideUrl && (
          <a href={c.guideUrl} target="_blank" rel="noreferrer">
            {t.cert.guide} ↗
          </a>
        )}
        {c.guideVersion && <span className="mono">{t.cert.guideVersion(c.guideVersion)}</span>}
      </div>
      {earned && (
        <p className="cert-earned">
          <b>✓ {t.cert.earnedTitle}.</b> {t.cert.earned(earned)}
        </p>
      )}
      <p className="cert-note">{t.cert.notAffiliated}</p>
    </div>
  );
}
