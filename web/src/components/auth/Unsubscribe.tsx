"use client";

import { useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { emailLinks } from "@/lib/api";

const NAMES = { streak_risk: "streakRisk", streak_lost: "streakLost", weekly: "weekly", review_due: "reviewDue" } as const;

/**
 * Asks before unsubscribing, so mail scanners that open the link from the
 * footer do not unsubscribe anyone. One-click unsubscribe from the mail app
 * posts to the API directly.
 */
export function Unsubscribe() {
  const { locale, t } = useI18n();
  const e = t.emails;
  const params = useSearchParams();
  const token = params.get("token") ?? "";
  const kind = params.get("kind") ?? "";
  const name = kind in NAMES ? e[NAMES[kind as keyof typeof NAMES]] : null;
  const [state, setState] = useState<"ask" | "busy" | "done" | "failed">(token ? "ask" : "failed");

  const confirm = async () => {
    setState("busy");
    try {
      await emailLinks.unsubscribe(token, name ? kind : undefined);
      setState("done");
    } catch {
      setState("failed");
    }
  };

  return (
    <div className="auth-card" role="status">
      <span className="kicker">{e.unsubTitle.toLowerCase()}</span>
      {state === "done" || state === "failed" ? (
        <>
          <h1>{state === "done" ? e.unsubDone : e.unsubFailed}</h1>
          <Link className="btn ghost" href={`/${locale}/profile#emails`}>
            {e.manage}
          </Link>
        </>
      ) : (
        <>
          <h1>{name ? e.unsubAsk(name) : e.unsubAll}</h1>
          <button type="button" className="btn" onClick={confirm} disabled={state === "busy"}>
            {e.unsubButton}
          </button>
          <Link className="btn ghost" href={`/${locale}/profile#emails`}>
            {e.manage}
          </Link>
        </>
      )}
    </div>
  );
}
