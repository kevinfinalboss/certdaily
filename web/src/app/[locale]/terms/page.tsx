import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { hasLocale, locales, localeTags } from "@/i18n/config";
import { dictionaries } from "@/i18n/dictionaries";
import { SiteNav } from "@/components/site/SiteNav";
import { SiteFooter } from "@/components/site/SiteFooter";
import { LegalDoc } from "@/components/legal/LegalDoc";
import { terms } from "@/legal/terms";

export async function generateMetadata({ params }: PageProps<"/[locale]/terms">): Promise<Metadata> {
  const { locale } = await params;
  const t = dictionaries[hasLocale(locale) ? locale : "en"];
  return {
    title: `${t.legal.termsTitle} · CertDaily`,
    alternates: { languages: Object.fromEntries(locales.map((l) => [localeTags[l], `/${l}/terms`])) },
  };
}

export default async function TermsPage({ params }: PageProps<"/[locale]/terms">) {
  const { locale } = await params;
  if (!hasLocale(locale)) notFound();
  const t = dictionaries[locale];
  return (
    <>
      <SiteNav locale={locale} t={t} />
      <main>
        <LegalDoc locale={locale} t={t} kicker="terms" title={t.legal.termsTitle} body={terms[locale]} />
      </main>
      <SiteFooter locale={locale} t={t} />
    </>
  );
}
