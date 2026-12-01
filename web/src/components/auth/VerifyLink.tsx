"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { auth, safeNext } from "@/lib/api";

/**
 * Signs in with the token of an email link. The token is posted from here
 * instead of being used by a plain GET, so mail scanners that open links do not spend it.
 */
export function VerifyLink() {
  const { locale, t } = useI18n();
  const params = useSearchParams();
  const token = params.get("token");
  const [rejected, setRejected] = useState(false);
  const failed = !token || rejected;
  const started = useRef(false);

  useEffect(() => {
    if (started.current || !token) return;
    started.current = true;
    const next = safeNext(params.get("next"), `/${locale}/learn`);
    auth.verifyLink(token, localeTags[locale]).then(
      () => window.location.replace(next),
      () => setRejected(true),
    );
  }, [token, params, locale]);

  return (
    <div className="auth-card" role="status">
      <span className="kicker">{t.auth.kicker}</span>
      {failed ? (
        <>
          <h1>{t.auth.verifyFailed}</h1>
          <Link className="btn" href={`/${locale}/login`}>
            {t.auth.tryAgain}
          </Link>
        </>
      ) : (
        <h1>{t.auth.verifying}</h1>
      )}
    </div>
  );
}
