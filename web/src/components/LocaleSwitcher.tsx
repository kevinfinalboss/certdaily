"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { localeCookie, localeNames, localeTags, locales, switchLocalePath } from "@/i18n/config";
import { useI18n } from "@/i18n/I18nProvider";

export function LocaleSwitcher() {
  const { locale, t } = useI18n();
  const pathname = usePathname();

  return (
    <nav className="locale-switcher" aria-label={t.language.label}>
      {locales.map((l) => (
        <Link
          key={l}
          href={switchLocalePath(pathname, l)}
          hrefLang={localeTags[l]}
          lang={localeTags[l]}
          aria-current={l === locale ? "true" : undefined}
          onClick={() => {
            document.cookie = `${localeCookie}=${l}; path=/; max-age=31536000; samesite=lax`;
          }}
        >
          {l === "en" ? "EN" : "PT"}
          <span className="sr-only"> {localeNames[l]}</span>
        </Link>
      ))}
    </nav>
  );
}
