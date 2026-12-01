import Link from "next/link";
import type { Locale } from "@/i18n/config";
import type { Dictionary } from "@/i18n/dictionaries";
import { Brand } from "@/components/Brand";
import { LocaleSwitcher } from "@/components/LocaleSwitcher";

export function SiteNav({ locale, t }: { locale: Locale; t: Dictionary }) {
  const home = `/${locale}`;
  return (
    <header className="site-nav">
      <div className="wrap">
        <Brand href={home} />
        <nav className="site-links" aria-label="Main">
          <Link href={`${home}#how`}>{t.nav.how}</Link>
          <Link href={`${home}#labs`}>{t.nav.labs}</Link>
          <Link href={`${home}#paths`}>{t.nav.paths}</Link>
          <Link href={`${home}/pricing`}>{t.nav.pricing}</Link>
        </nav>
        <div className="nav-actions">
          <LocaleSwitcher />
          <Link className="btn ghost login" href={`${home}/login`}>
            {t.nav.login}
          </Link>
          <Link className="btn" href={`${home}/learn`}>
            {t.nav.startFree}
          </Link>
        </div>
      </div>
    </header>
  );
}
