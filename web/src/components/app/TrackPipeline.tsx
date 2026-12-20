"use client";

import Link from "next/link";
import type { Activity, ConceptSummary, LabSummary, Track, Unit } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { timeAgo } from "@/lib/format";
import { CertificationBanner } from "./CertificationBanner";
import { progressOf } from "@/lib/tracks";
import { Icon } from "@/components/icons";

function lastPassed(activity: Activity | null) {
  const map = new Map<string, string>();
  for (const e of activity?.recent ?? []) if (!map.has(e.lesson)) map.set(e.lesson, e.completedAt);
  return map;
}

export function TrackHeader({ track, children }: { track: Track; children?: React.ReactNode }) {
  const { locale, t } = useI18n();
  const p = progressOf(track);
  return (
    <>
      <div className="crumbs">
        <Link href={`/${locale}/tracks`}>tracks</Link>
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
            <i style={{ width: `${p.pct}%` }} />
          </div>
          <span>
            {p.passed}/{p.total} {t.learn.jobsPassed}
          </span>
        </div>
      </div>
      {track.certification && <CertificationBanner track={track} />}
      {children}
    </>
  );
}

function ConceptJob({ concept, first }: { concept: ConceptSummary; first: boolean }) {
  const { locale, t } = useI18n();
  return (
    <Link href={`/${locale}/man/${concept.name}`} className={`job doc ${concept.read ? "passed" : ""}`}>
      <span className="st">
        <Icon name={concept.read ? "check" : "book"} />
      </span>
      <span className="name">
        <b>{concept.title}</b>
        <span>
          man {concept.name} · {t.tracks.minutes(concept.readingMinutes)}
        </span>
      </span>
      <span className="right">{concept.read ? `✓ ${t.tracks.read}` : first ? t.tracks.readFirst : ""}</span>
    </Link>
  );
}

function LabJob({ lab }: { lab: LabSummary }) {
  const { locale, t } = useI18n();
  return (
    <Link href={`/${locale}/labs`} className={`job lab ${lab.passed ? "passed" : ""}`}>
      <span className="st">
        <Icon name={lab.passed ? "check" : "term"} />
      </span>
      <span className="name">
        <b>{lab.title}</b>
        <span>
          {lab.name} · ~{lab.minutes} min · +{lab.xp} xp
        </span>
      </span>
      <span className="right">{lab.passed ? `✓ ${t.learn.passed}` : t.tracks.openLab}</span>
    </Link>
  );
}

/** The job that closes a module of a certification track: its checkpoint. */
function CheckpointJob({ track, unit }: { track: Track; unit: Unit }) {
  const { locale, t } = useI18n();
  const cp = unit.checkpoint!;
  const href = `/${locale}/checkpoint/${track.name}/${unit.id}`;
  const meta = (
    <span className="name">
      <b>{t.cert.checkpoint}</b>
      <span>{t.cert.checkpointMeta(cp.size, cp.passPercent)}</span>
    </span>
  );
  if (cp.passed) {
    return (
      <Link href={href} className="job release passed">
        <span className="st">
          <Icon name="check" />
        </span>
        {meta}
        <span className="right">
          ✓ {t.cert.passed} · {t.cert.checkpointRetry}
        </span>
      </Link>
    );
  }
  if (cp.ready) {
    return (
      <Link href={href} className="job release ready">
        <span className="st">
          <Icon name="play" />
        </span>
        {meta}
        <span className="right">
          <span className="btn sm">
            <span>{t.cert.checkpointStart}</span>
            <kbd>⏎</kbd>
          </span>
        </span>
      </Link>
    );
  }
  return (
    <div className="job release queued" aria-disabled="true">
      <span className="st">
        <Icon name={unit.locked ? "lock" : "tag"} />
      </span>
      {meta}
      <span className="right">{unit.locked ? t.learn.queued : t.cert.checkpointPending}</span>
    </div>
  );
}

/**
 * A track as a CI pipeline: units are stages, and each stage runs its jobs in
 * order: read the concepts, pass the lessons, then apply them in labs. In a
 * certification track a stage is a module of the exam: it ends with a
 * checkpoint, and the next module stays locked until it is passed.
 */
export function TrackPipeline({ track, activity }: { track: Track; activity: Activity | null }) {
  const { locale, t } = useI18n();
  const labs = track.labs ?? [];
  const tag = localeTags[locale];
  const cert = Boolean(track.certification);
  const lessons = track.units.filter((u) => !u.locked).flatMap((u) => u.lessons);
  const next = lessons.find((l) => !l.completed)?.name;
  const when = lastPassed(activity);

  return (
    <section>
      {track.units.map((unit, ui) => {
        const unitPassed = unit.lessons.filter((l) => l.completed).length;
        const lessonsDone = unit.lessons.length > 0 && unitPassed === unit.lessons.length;
        const done = lessonsDone && (!unit.checkpoint || unit.checkpoint.passed);
        const active = unit.lessons.some((l) => l.name === next) || Boolean(unit.checkpoint?.ready && !unit.checkpoint.passed);
        return (
          <div key={unit.id} className={`stage ${done ? "done" : active ? "active" : ""} ${unit.locked ? "locked" : ""}`}>
            <div className="stage-head">
              <span className="sdot">{done ? "✓" : unit.locked ? <Icon name="lock" /> : ui + 1}</span>
              <h2>{unit.title}</h2>
              <span className="mono">
                {cert ? t.cert.module(ui + 1) : t.learn.stage(ui + 1)} · {unitPassed}/{unit.lessons.length}
                {unit.weight ? ` · ${t.cert.weight(unit.weight)}` : ""}
              </span>
            </div>
            {unit.description && <p className="stage-desc">{unit.description}</p>}
            {unit.locked && <p className="stage-desc">{t.cert.locked}</p>}
            <div className="jobs">
              {(unit.concepts ?? []).map((c, i) => (
                <ConceptJob key={c.name} concept={c} first={i === 0 && !c.read && !done} />
              ))}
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
              {(unit.labs ?? []).map((lab) => (
                <LabJob key={lab.name} lab={lab} />
              ))}
              {unit.checkpoint ? (
                <CheckpointJob track={track} unit={unit} />
              ) : (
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
              )}
            </div>
          </div>
        );
      })}

      {labs.length > 0 && (
        <div className="stage">
          <div className="stage-head">
            <span className="sdot">
              <Icon name="term" />
            </span>
            <h2>{t.tracks.labsStage}</h2>
            <span className="mono">
              {labs.filter((l) => l.passed).length}/{labs.length}
            </span>
          </div>
          <div className="jobs">
            {labs.map((lab) => (
              <LabJob key={lab.name} lab={lab} />
            ))}
          </div>
        </div>
      )}
    </section>
  );
}
