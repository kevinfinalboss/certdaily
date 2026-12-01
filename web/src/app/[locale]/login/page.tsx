import { Suspense } from "react";
import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { hasLocale } from "@/i18n/config";
import { dictionaries } from "@/i18n/dictionaries";
import { SiteNav } from "@/components/site/SiteNav";
import { LoginCard } from "@/components/auth/LoginCard";

export async function generateMetadata({ params }: PageProps<"/[locale]/login">): Promise<Metadata> {
  const { locale } = await params;
  const t = dictionaries[hasLocale(locale) ? locale : "en"];
  return { title: `${t.nav.login} · CertDaily`, robots: { index: false } };
}

export default async function Login({ params }: PageProps<"/[locale]/login">) {
  const { locale } = await params;
  if (!hasLocale(locale)) notFound();
  const t = dictionaries[locale];
  return (
    <>
      <SiteNav locale={locale} t={t} />
      <main className="auth-page">
        <Suspense fallback={<div className="auth-card" />}>
          <LoginCard />
        </Suspense>
      </main>
    </>
  );
}
