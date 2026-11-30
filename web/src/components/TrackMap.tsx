"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { apiFor, type Me, type Track } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { BoltIcon, CheckIcon, FlameIcon, StarIcon } from "@/components/icons";
import { LocaleSwitcher } from "@/components/LocaleSwitcher";

const ZIGZAG = [0, 56, 84, 56, 0, -56, -84, -56];

export function TrackMap() {
  const { locale, t } = useI18n();
  const api = useMemo(() => apiFor(localeTags[locale]), [locale]);
  const [me, setMe] = useState<Me | null>(null);
  const [tracks, setTracks] = useState<Track[] | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    Promise.all([api.me(), api.tracks()])
      .then(([m, t]) => {
        setMe(m);
        setTracks(t);
      })
      .catch(() => setFailed(true));
  }, [api]);

  const firstOpen = tracks?.flatMap((t) => t.units.flatMap((u) => u.lessons)).find((l) => !l.completed)?.name;

  return (
    <div className="home">
      <header className="appbar">
        <div className="brand">
          Cert<span>Daily</span>
        </div>
        <div className="counters">
          <div
            className={`counter streak ${me?.practicedToday ? "" : "cold"}`}
            title={me?.practicedToday ? t.learn.streakDone : t.learn.streakTodo}
          >
            <FlameIcon />
            {me?.streak ?? 0}
          </div>
          <div className="counter xp" title={t.learn.xp}>
            <BoltIcon />
            {me?.xp ?? 0}
          </div>
          <LocaleSwitcher />
        </div>
      </header>

      {failed && <p className="notice">{t.learn.apiDown}</p>}
      {!failed && tracks === null && <p className="notice">{t.learn.loading}</p>}
      {tracks?.length === 0 && <p className="notice">{t.learn.empty}</p>}

      {tracks?.map((track) => (
        <section key={track.name}>
          <div className="track-head">
            <h2>{track.title}</h2>
            {track.description && <p>{track.description}</p>}
          </div>
          {track.units.map((unit, ui) => {
            let step = 0;
            return (
              <div key={unit.id}>
                <div className="unit-banner">
                  <small>{t.learn.unit(ui + 1)}</small>
                  <strong>{unit.title}</strong>
                  {unit.description && <span>{unit.description}</span>}
                </div>
                <div className="path">
                  {unit.lessons.map((lesson) => {
                    const isNext = lesson.name === firstOpen;
                    const offset = ZIGZAG[step++ % ZIGZAG.length];
                    return (
                      <div
                        key={lesson.name}
                        className={`node-wrap ${isNext ? "next" : ""}`}
                        style={{ translate: `${offset}px 0` }}
                      >
                        {isNext && <span className="start-tag">{t.learn.start}</span>}
                        <Link
                          href={`/${locale}/lesson/${lesson.name}`}
                          className={`node ${lesson.completed ? "done" : isNext ? "next" : ""}`}
                          aria-label={lesson.completed ? `${lesson.title}, ${t.learn.completed}` : lesson.title}
                        >
                          {lesson.completed ? <CheckIcon /> : <StarIcon />}
                        </Link>
                        <span className="node-label">{lesson.title}</span>
                      </div>
                    );
                  })}
                </div>
              </div>
            );
          })}
        </section>
      ))}
    </div>
  );
}
