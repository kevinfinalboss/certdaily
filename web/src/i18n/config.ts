/** Locales as they appear in URLs. */
export const locales = ["en", "pt-br"] as const;
export type Locale = (typeof locales)[number];

/** BCP 47 tags for html lang, hreflang and the API. */
export const localeTags: Record<Locale, string> = {
  en: "en",
  "pt-br": "pt-BR",
};

export const defaultLocale: Locale = "en";
export const localeCookie = "NEXT_LOCALE";

export const localeNames: Record<Locale, string> = {
  en: "English",
  "pt-br": "Português",
};

export function hasLocale(value: string): value is Locale {
  return (locales as readonly string[]).includes(value);
}

/** Finds a supported locale ignoring case, so /pt-BR maps to /pt-br. */
export function findLocale(value: string): Locale | undefined {
  return locales.find((l) => l === value.toLowerCase());
}

/** Picks the best supported locale for an Accept-Language header. */
export function matchLocale(acceptLanguage: string | null | undefined): Locale {
  if (!acceptLanguage) return defaultLocale;
  const wanted = acceptLanguage
    .split(",")
    .map((part) => {
      const [tag, ...params] = part.trim().split(";");
      const q = params.find((p) => p.trim().startsWith("q="));
      return { tag: tag.trim().toLowerCase(), q: q ? Number(q.trim().slice(2)) || 0 : 1 };
    })
    .filter((w) => w.tag && w.tag !== "*")
    .sort((a, b) => b.q - a.q);

  for (const { tag } of wanted) {
    const exact = locales.find((l) => l.toLowerCase() === tag);
    if (exact) return exact;
    const lang = tag.split("-")[0];
    const sameLanguage = locales.find((l) => l.toLowerCase().split("-")[0] === lang);
    if (sameLanguage) return sameLanguage;
  }
  return defaultLocale;
}

/** Replaces the locale segment of a pathname. */
export function switchLocalePath(pathname: string, locale: Locale): string {
  const [, first, ...rest] = pathname.split("/");
  const tail = hasLocale(first ?? "") ? rest : [first, ...rest].filter(Boolean);
  return `/${[locale, ...tail].join("/")}`;
}
