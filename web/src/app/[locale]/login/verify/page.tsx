import { Suspense } from "react";
import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { hasLocale } from "@/i18n/config";
import { dictionaries } from "@/i18n/dictionaries";
import { SiteNav } from "@/components/site/SiteNav";
import { VerifyLink } from "@/components/auth/VerifyLink";

// The URL carries a sign-in token: keep it out of Referer headers and search engines.
export const metadata: Metadata = { referrer: "no-referrer", robots: { index: false } };

export default async function Verify({ params }: PageProps<"/[locale]/login/verify">) {
  const { locale } = await params;
  if (!hasLocale(locale)) notFound();
  const t = dictionaries[locale];
  return (
    <>
      <SiteNav locale={locale} t={t} />
      <main className="auth-page">
        <Suspense fallback={<div className="auth-card" />}>
          <VerifyLink />
        </Suspense>
      </main>
    </>
  );
}
