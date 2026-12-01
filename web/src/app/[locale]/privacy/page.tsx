import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { hasLocale, locales, localeTags } from "@/i18n/config";
import { dictionaries } from "@/i18n/dictionaries";
import { SiteNav } from "@/components/site/SiteNav";
import { SiteFooter } from "@/components/site/SiteFooter";
import { LegalDoc } from "@/components/legal/LegalDoc";
import { privacy } from "@/legal/privacy";

export async function generateMetadata({ params }: PageProps<"/[locale]/privacy">): Promise<Metadata> {
  const { locale } = await params;
  const t = dictionaries[hasLocale(locale) ? locale : "en"];
  return {
    title: `${t.legal.privacyTitle} · CertDaily`,
    alternates: { languages: Object.fromEntries(locales.map((l) => [localeTags[l], `/${l}/privacy`])) },
  };
}

export default async function PrivacyPage({ params }: PageProps<"/[locale]/privacy">) {
  const { locale } = await params;
  if (!hasLocale(locale)) notFound();
  const t = dictionaries[locale];
  return (
    <>
      <SiteNav locale={locale} t={t} />
      <main>
        <LegalDoc locale={locale} t={t} kicker="privacy" title={t.legal.privacyTitle} body={privacy[locale]} />
      </main>
      <SiteFooter locale={locale} t={t} />
    </>
  );
}
