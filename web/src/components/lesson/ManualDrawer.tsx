"use client";

import { useEffect } from "react";
import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { Markdown } from "@/components/Markdown";
import { Icon } from "@/components/icons";

/** The manual page for the current question, beside the exercise, like man in a terminal. */
export function ManualDrawer({ name, onClose }: { name: string; onClose: () => void }) {
  const { t } = useI18n();
  const api = useApi();
  const concept = useLoad(() => api.concept(name), name);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div className="manual-layer" onClick={onClose}>
      <aside className="manual" role="dialog" aria-modal="true" aria-label={t.lesson.manual} onClick={(e) => e.stopPropagation()}>
        <header>
          <span className="mono">man {name}</span>
          <button className="icon-btn" onClick={onClose} aria-label={t.lesson.closeManual} autoFocus>
            <Icon name="close" />
          </button>
        </header>
        <div className="manual-body">
          {concept.error && <p className="loading">{t.app.apiDown}</p>}
          {!concept.data && !concept.error && <p className="loading">{t.app.loading}</p>}
          {concept.data && (
            <>
              <h2>{concept.data.title}</h2>
              <p className="manual-summary">{concept.data.summary}</p>
              <Markdown text={concept.data.body} />
            </>
          )}
        </div>
      </aside>
    </div>
  );
}
