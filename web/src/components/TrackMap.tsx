"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, type Me, type Track } from "@/lib/api";
import { BoltIcon, CheckIcon, FlameIcon, StarIcon } from "@/components/icons";

const ZIGZAG = [0, 56, 84, 56, 0, -56, -84, -56];

export function TrackMap() {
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
  }, []);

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
            title={me?.practicedToday ? "Você já praticou hoje" : "Faça uma lição para manter a sequência"}
          >
            <FlameIcon />
            {me?.streak ?? 0}
          </div>
          <div className="counter xp" title="XP total">
            <BoltIcon />
            {me?.xp ?? 0}
          </div>
        </div>
      </header>

      {failed && <p className="notice">Não deu para falar com a API. Confira se o ambiente está rodando (make dev).</p>}
      {!failed && tracks === null && <p className="notice">Carregando trilhas…</p>}
      {tracks?.length === 0 && <p className="notice">Nenhuma trilha publicada ainda. Aplique o conteúdo em content/.</p>}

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
                  <small>Unidade {ui + 1}</small>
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
                        {isNext && <span className="start-tag">Começar</span>}
                        <Link
                          href={`/licao/${lesson.name}`}
                          className={`node ${lesson.completed ? "done" : isNext ? "next" : ""}`}
                          aria-label={`${lesson.title}${lesson.completed ? ", concluída" : ""}`}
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
