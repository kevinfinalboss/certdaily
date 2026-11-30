import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { hasLocale } from "@/i18n/config";
import { dictionaries } from "@/i18n/dictionaries";
import { SiteNav } from "@/components/site/SiteNav";
import { SiteFooter } from "@/components/site/SiteFooter";
import { PricingPlans } from "@/components/site/PricingPlans";
import { Faq } from "@/components/site/Landing";

export async function generateMetadata({ params }: PageProps<"/[locale]/pricing">): Promise<Metadata> {
  const { locale } = await params;
  return { title: dictionaries[hasLocale(locale) ? locale : "en"].meta.pricingTitle };
}

export default async function Pricing({ params }: PageProps<"/[locale]/pricing">) {
  const { locale } = await params;
  if (!hasLocale(locale)) notFound();
  const t = dictionaries[locale];
  return (
    <>
      <SiteNav locale={locale} t={t} />
      <main>
        <div className="page-head">
          <div className="wrap">
            <span className="kicker">{t.pricing.kicker}</span>
            <h1>{t.pricing.title}</h1>
            <p>{t.pricing.lede}</p>
          </div>
        </div>
        <section className="section" style={{ paddingTop: 40 }}>
          <div className="wrap">
            <PricingPlans />
          </div>
        </section>
        <section className="section alt">
          <div className="wrap">
            <div className="sec-head center">
              <span className="kicker">faq</span>
              <h2>{t.faq.title}</h2>
            </div>
            <Faq t={t} />
          </div>
        </section>
      </main>
      <SiteFooter locale={locale} t={t} />
    </>
  );
}
