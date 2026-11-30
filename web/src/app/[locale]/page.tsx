import { notFound } from "next/navigation";
import { hasLocale } from "@/i18n/config";
import { dictionaries } from "@/i18n/dictionaries";
import { Landing } from "@/components/site/Landing";

export default async function Home({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  if (!hasLocale(locale)) notFound();
  return <Landing locale={locale} t={dictionaries[locale]} />;
}
