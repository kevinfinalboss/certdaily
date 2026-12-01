import Link from "next/link";
import type { Locale } from "@/i18n/config";
import type { Dictionary } from "@/i18n/dictionaries";
import { LocaleSwitcher } from "@/components/LocaleSwitcher";

export function SiteFooter({ locale, t }: { locale: Locale; t: Dictionary }) {
  const home = `/${locale}`;
  return (
    <footer className="site-footer">
      <div className="wrap">
        <span>© 2026 CertDaily</span>
        <nav aria-label="Footer">
          <Link href={`${home}#how`}>{t.nav.how}</Link>
          <Link href={`${home}/pricing`}>{t.nav.pricing}</Link>
          <Link href={`${home}/terms`}>{t.nav.terms}</Link>
          <Link href={`${home}/privacy`}>{t.nav.privacy}</Link>
          <LocaleSwitcher />
        </nav>
      </div>
    </footer>
  );
}
