"use client";

import { useState } from "react";
import Link from "next/link";
import type { ConceptSummary } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { Icon } from "@/components/icons";
import { ApiDown } from "./panels";

function matches(c: ConceptSummary, q: string) {
  const s = q.trim().toLowerCase();
  return !s || c.title.toLowerCase().includes(s) || c.summary.toLowerCase().includes(s) || c.name.includes(s);
}

/** Every concept, grouped by track and unit, like the sections of a man page index. */
export function ManPage() {
  const { locale, t } = useI18n();
  const api = useApi();
  const tracks = useLoad(() => api.tracks(), api);
  const [query, setQuery] = useState("");

  const groups = (tracks.data ?? [])
    .map((track) => ({
      track,
      units: track.units
        .map((unit) => ({ unit, concepts: unit.concepts.filter((c) => matches(c, query)) }))
        .filter((u) => u.concepts.length > 0),
    }))
    .filter((g) => g.units.length > 0);
  const total = (tracks.data ?? []).reduce((n, tr) => n + tr.units.reduce((m, u) => m + u.concepts.length, 0), 0);

  return (
    <>
      <div className="page-title">
        <span className="kicker">man</span>
        <h1>{t.man.title}</h1>
        <p>{t.man.lede}</p>
      </div>
      {tracks.error && <ApiDown onRetry={tracks.reload} />}
      {tracks.data === null && !tracks.error && <p className="loading">{t.app.loading}</p>}
      {tracks.data && total === 0 && <p className="notice">{t.man.empty}</p>}
      {total > 0 && (
        <label className="man-search">
          <span className="mono">$ man -k</span>
          <input type="search" value={query} onChange={(e) => setQuery(e.target.value)} placeholder={t.man.search} aria-label={t.man.search} />
        </label>
      )}
      {total > 0 && groups.length === 0 && <p className="notice">{t.man.noResults}</p>}
      {groups.map(({ track, units }) => (
        <section key={track.name} className="man-track">
          <h2 className="section-label">
            <Link href={`/${locale}/tracks/${track.name}`}>{track.title}</Link>
          </h2>
          {units.map(({ unit, concepts }) => (
            <div key={unit.id} className="man-unit">
              <h3>{unit.title}</h3>
              <div className="man-list">
                {concepts.map((c) => (
                  <Link key={c.name} href={`/${locale}/man/${c.name}`} className={`man-item ${c.read ? "read" : ""}`}>
                    <span className="st">
                      <Icon name={c.read ? "check" : "book"} />
                    </span>
                    <span className="name">
                      <b>{c.title}</b>
                      <span>{c.summary}</span>
                    </span>
                    <span className="right mono">{c.read ? `✓ ${t.man.read}` : t.man.minutes(c.readingMinutes)}</span>
                  </Link>
                ))}
              </div>
            </div>
          ))}
        </section>
      ))}
    </>
  );
}
