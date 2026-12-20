"use client";

import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { ApiError, auth, safeNext } from "@/lib/api";

/** Sign-in with a link by email. */
export function LoginCard() {
  const { locale, t } = useI18n();
  const a = t.auth;
  const params = useSearchParams();
  const next = safeNext(params.get("next"), `/${locale}/learn`);
  const [email, setEmail] = useState("");
  const [state, setState] = useState<"idle" | "sending" | "sent">("idle");
  const [error, setError] = useState<string | null>(params.get("error"));

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setState("sending");
    setError(null);
    try {
      await auth.requestLink(email, next, localeTags[locale]);
      setState("sent");
    } catch (err) {
      setError(err instanceof ApiError && typeof err.body.code === "string" ? err.body.code : "generic");
      setState("idle");
    }
  };

  if (state === "sent") {
    return (
      <div className="auth-card" role="status">
        <span className="kicker">{a.kicker}</span>
        <h1>{a.sentTitle}</h1>
        <p>{a.sent(email)}</p>
        <button type="button" className="btn ghost" onClick={() => setState("idle")}>
          {a.useAnother}
        </button>
      </div>
    );
  }

  return (
    <div className="auth-card">
      <span className="kicker">{a.kicker}</span>
      <h1>{a.title}</h1>
      <p>{a.lede}</p>
      {error && (
        <p className="auth-error" role="alert">
          {a.errors[error] ?? a.errors.generic}
        </p>
      )}
      <form className="auth-form" onSubmit={submit}>
        <label htmlFor="auth-email">{a.email}</label>
        <input
          id="auth-email"
          type="email"
          name="email"
          autoComplete="email"
          inputMode="email"
          required
          maxLength={254}
          placeholder={a.emailPlaceholder}
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <button type="submit" className="btn lg" disabled={state === "sending"}>
          {state === "sending" ? a.sending : a.send}
        </button>
      </form>
      <p className="auth-fine">{a.guestNote}</p>
    </div>
  );
}
