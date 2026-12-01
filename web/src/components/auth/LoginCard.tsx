"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { ApiError, auth, safeNext } from "@/lib/api";

function GitHubMark() {
  return (
    <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" fill="currentColor">
      <path d="M12 .5C5.65.5.5 5.65.5 12a11.5 11.5 0 0 0 7.86 10.92c.58.1.79-.25.79-.56v-2c-3.2.7-3.87-1.37-3.87-1.37-.52-1.33-1.28-1.68-1.28-1.68-1.04-.71.08-.7.08-.7 1.15.08 1.76 1.18 1.76 1.18 1.03 1.76 2.69 1.25 3.35.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.26.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.04 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.77 0c2.2-1.49 3.17-1.18 3.17-1.18.62 1.58.23 2.75.11 3.04.74.8 1.18 1.82 1.18 3.08 0 4.41-2.69 5.38-5.26 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z" />
    </svg>
  );
}

function GoogleMark() {
  return (
    <svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
      <path fill="#4285F4" d="M23.5 12.27c0-.85-.08-1.67-.22-2.45H12v4.64h6.45a5.52 5.52 0 0 1-2.39 3.62v3h3.87c2.26-2.09 3.57-5.16 3.57-8.81Z" />
      <path fill="#34A853" d="M12 24c3.24 0 5.96-1.07 7.94-2.9l-3.87-3c-1.08.72-2.45 1.15-4.07 1.15-3.13 0-5.78-2.11-6.73-4.95H1.27v3.1A12 12 0 0 0 12 24Z" />
      <path fill="#FBBC05" d="M5.27 14.3a7.2 7.2 0 0 1 0-4.6V6.6h-4a12 12 0 0 0 0 10.8l4-3.1Z" />
      <path fill="#EA4335" d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.43-3.43A11.97 11.97 0 0 0 1.27 6.6l4 3.1C6.22 6.86 8.87 4.75 12 4.75Z" />
    </svg>
  );
}

const marks: Record<string, () => React.ReactElement> = { github: GitHubMark, google: GoogleMark };

/** Sign-in options: the configured OAuth providers and a link by email. */
export function LoginCard() {
  const { locale, t } = useI18n();
  const a = t.auth;
  const params = useSearchParams();
  const next = safeNext(params.get("next"), `/${locale}/learn`);
  const [providers, setProviders] = useState<string[]>([]);
  const [email, setEmail] = useState("");
  const [state, setState] = useState<"idle" | "sending" | "sent">("idle");
  const [error, setError] = useState<string | null>(params.get("error"));

  useEffect(() => {
    auth.providers().then(
      (p) => setProviders(p.filter((name) => name in marks)),
      () => setProviders([]),
    );
  }, []);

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
      {providers.length > 0 && (
        <div className="auth-providers">
          {providers.map((name) => {
            const Mark = marks[name];
            return (
              <a key={name} className="btn ghost lg" href={auth.startUrl(name, next)}>
                <Mark />
                {name === "github" ? a.github : a.google}
              </a>
            );
          })}
        </div>
      )}
      <form className="auth-form" onSubmit={submit}>
        {providers.length > 0 && <span className="auth-or">{a.or}</span>}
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
      <p className="auth-fine">
        {a.terms[0]}
        <Link href={`/${locale}/terms`}>{a.terms[1]}</Link>
        {a.terms[2]}
        <Link href={`/${locale}/privacy`}>{a.terms[3]}</Link>
        {a.terms[4]}
      </p>
    </div>
  );
}
