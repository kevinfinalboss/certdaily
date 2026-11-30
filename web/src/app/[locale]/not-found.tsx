"use client";

import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";

export default function NotFound() {
  const { locale, t } = useI18n();
  return (
    <main className="wrap" style={{ minHeight: "70dvh", display: "grid", alignContent: "center", gap: 18 }}>
      <div className="term" style={{ maxWidth: 560 }}>
        <div className="term-head">
          <i />
          <i />
          <i />
          <span>bash</span>
        </div>
        <div className="lbody">
          <div>
            <span className="b">$</span> curl -I {"<this page>"}
          </div>
          <div className="r">HTTP/1.1 404 Not Found</div>
        </div>
      </div>
      <h1 style={{ fontSize: "clamp(28px, 4vw, 40px)" }}>{t.notFound.title}</h1>
      <p style={{ color: "var(--muted)" }}>{t.notFound.text}</p>
      <div>
        <Link className="btn" href={`/${locale}`}>
          {t.notFound.home}
        </Link>
      </div>
    </main>
  );
}
