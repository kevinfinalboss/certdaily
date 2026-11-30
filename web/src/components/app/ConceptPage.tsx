"use client";

import { useState } from "react";
import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { Icon } from "@/components/icons";
import { Markdown } from "@/components/Markdown";
import { ApiError } from "@/lib/api";
import { ApiDown } from "./panels";

export function ConceptPage({ name }: { name: string }) {
  const { locale, t } = useI18n();
  const api = useApi();
  // A missing concept loads as { concept: null } so it is told apart from a failed request.
  const loaded = useLoad(
    () =>
      api.concept(name).then(
        (concept) => ({ concept }),
        (e) => {
          if (e instanceof ApiError && e.status === 404) return { concept: null };
          throw e;
        },
      ),
    `${locale}:${name}`,
  );
  // Remembers which concept was just marked, so moving to a related concept starts unread.
  const [marked, setMarked] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const read = marked === name || !!loaded.data?.concept?.read;

  const markRead = async () => {
    setSaving(true);
    try {
      await api.readConcept(name);
      setMarked(name);
    } finally {
      setSaving(false);
    }
  };

  const back = (
    <Link className="btn sm" href={`/${locale}/man`}>
      {t.man.back}
    </Link>
  );
  if (loaded.data && !loaded.data.concept) {
    return (
      <div className="notice">
        <span className="dot" style={{ "--c": "var(--fail)" } as React.CSSProperties} />
        <div className="empty-state">
          <span>{t.man.notFound}</span>
          {back}
        </div>
      </div>
    );
  }
  if (loaded.error) return <ApiDown onRetry={loaded.reload} />;
  const c = loaded.data?.concept;
  if (!c) return <p className="loading">{t.app.loading}</p>;

  return (
    <div className="concept">
      <div className="crumbs">
        <Link href={`/${locale}/man`}>man</Link>
        <span>/</span>
        <Link href={`/${locale}/tracks/${c.track.name}`}>{c.track.name}</Link>
        <span>/</span>
        <b>{c.name}</b>
      </div>
      <article className="concept-body">
        <header className="concept-head">
          <span className="kicker">
            {c.unit.title} · {t.man.minutes(c.readingMinutes)}
          </span>
          <h1>{c.title}</h1>
          <p>{c.summary}</p>
        </header>
        <Markdown text={c.body} />
        <div className="concept-done">
          {read ? (
            <span className="pill">
              <span className="dot" style={{ "--c": "var(--run)" } as React.CSSProperties} />
              {t.man.markedRead}
            </span>
          ) : (
            <button className="btn" onClick={markRead} disabled={saving}>
              <Icon name="check" />
              <span>{t.man.markRead}</span>
            </button>
          )}
        </div>
      </article>

      <aside className="concept-side">
        {(c.lessons.length > 0 || c.labs.length > 0) && (
          <section className="panel">
            <div className="panel-head">
              <h2>{t.man.practice}</h2>
            </div>
            <div className="jobs">
              {c.lessons.map((l) => (
                <Link key={l.name} href={`/${locale}/lesson/${l.name}`} className={`job ${l.completed ? "passed" : ""}`}>
                  <span className="st">
                    <Icon name={l.completed ? "check" : "play"} />
                  </span>
                  <span className="name">
                    <b>{l.title}</b>
                    <span>{t.learn.exercises(l.exerciseCount)}</span>
                  </span>
                </Link>
              ))}
              {c.labs.map((l) => (
                <Link key={l.name} href={`/${locale}/labs`} className={`job lab ${l.passed ? "passed" : ""}`}>
                  <span className="st">
                    <Icon name={l.passed ? "check" : "term"} />
                  </span>
                  <span className="name">
                    <b>{l.title}</b>
                    <span>
                      lab · ~{l.minutes} min · +{l.xp} xp
                    </span>
                  </span>
                </Link>
              ))}
            </div>
          </section>
        )}
        {c.related.length > 0 && (
          <section className="panel">
            <div className="panel-head">
              <h2>{t.man.related}</h2>
            </div>
            <div className="jobs">
              {c.related.map((r) => (
                <Link key={r.name} href={`/${locale}/man/${r.name}`} className={`job ${r.read ? "passed" : ""}`}>
                  <span className="st">
                    <Icon name={r.read ? "check" : "book"} />
                  </span>
                  <span className="name">
                    <b>{r.title}</b>
                    <span>{r.summary}</span>
                  </span>
                </Link>
              ))}
            </div>
          </section>
        )}
      </aside>
    </div>
  );
}
