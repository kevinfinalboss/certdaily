"use client";

import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { useApi, useLoad } from "@/lib/useApi";
import { Icon } from "@/components/icons";

function day(date: string, tag: string) {
  return new Date(`${date}T00:00:00`).toLocaleDateString(tag, { weekday: "short", day: "numeric", month: "short" });
}

/** Today's review shift: how many alerts wait and a button to take them. */
export function ShiftCard() {
  const { locale, t } = useI18n();
  const s = t.shift;
  const api = useApi();
  const status = useLoad(() => api.shift(), api);
  const st = status.data;
  if (!st) return null;

  const ready = st.due > 0 && !st.doneToday;
  return (
    <section className={`shift-card ${ready ? "ready" : st.doneToday ? "done" : "idle"}`}>
      <div className="shift-head">
        <span className="kicker">{s.kicker}</span>
        <span className={`dot ${ready ? "live" : ""}`} style={{ "--c": ready ? "var(--fail)" : "var(--run)" } as React.CSSProperties} />
      </div>
      {ready ? (
        <>
          <h2>{s.title}</h2>
          <p className="shift-count mono">{s.alerts(st.size)}</p>
          <p className="shift-text">{s.pitch}</p>
          <Link className="btn" href={`/${locale}/oncall`}>
            <Icon name="review" />
            <span>{s.start}</span>
          </Link>
        </>
      ) : st.doneToday ? (
        <>
          <h2>
            <Icon name="check" /> {s.doneTitle}
          </h2>
          <p className="shift-text">{st.due > 0 ? s.doneMore(st.due) : s.doneNone}</p>
          {st.due > 0 && (
            <Link className="btn ghost sm" href={`/${locale}/oncall`}>
              {s.start}
            </Link>
          )}
        </>
      ) : (
        <>
          <h2>{s.emptyTitle}</h2>
          <p className="shift-text">{st.nextDue ? s.nextOn(day(st.nextDue, localeTags[locale])) : s.noHistory}</p>
        </>
      )}
    </section>
  );
}
