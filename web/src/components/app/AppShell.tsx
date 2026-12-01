"use client";

import { Suspense } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { Brand } from "@/components/Brand";
import { Icon, type IconName } from "@/components/icons";
import { LocaleSwitcher } from "@/components/LocaleSwitcher";
import { formatNumber } from "@/lib/format";
import { AppDataProvider, useAppData } from "./AppData";

type TabKey = "learn" | "tracks" | "man" | "review" | "labs" | "leaderboard" | "profile";

const TABS: { key: TabKey; icon: IconName }[] = [
  { key: "learn", icon: "map" },
  { key: "tracks", icon: "layers" },
  { key: "man", icon: "book" },
  { key: "review", icon: "review" },
  { key: "labs", icon: "term" },
  { key: "leaderboard", icon: "rank" },
];

const MOBILE_TABS: TabKey[] = ["learn", "tracks", "review", "labs", "profile"];

function StatusPills() {
  const { locale, t } = useI18n();
  const { me } = useAppData();
  const streak = me?.streak ?? 0;
  return (
    <div className="pills" aria-label={t.app.uptime}>
      <span className="pill" title={t.app.uptime}>
        <span className={`dot ${me?.practicedToday ? "" : "live"}`} style={{ "--c": me?.practicedToday ? "var(--run)" : "var(--pend)" } as React.CSSProperties} />
        {streak}d
      </span>
      <span className="pill hide-sm" title={t.app.budget}>
        <span className="budget">
          {Array.from({ length: 5 }, (_, i) => (
            <i key={i} />
          ))}
        </span>
      </span>
      <span className="pill" title={t.app.xp} style={{ color: "var(--pend)" }}>
        {formatNumber(me?.xp ?? 0, localeTags[locale])} xp
      </span>
    </div>
  );
}

function TabLinks({ variant, active }: { variant: "top" | "bottom"; active: TabKey | null }) {
  const { locale, t } = useI18n();
  const base = `/${locale}`;
  const keys = variant === "top" ? TABS.map((tab) => tab.key) : MOBILE_TABS;
  return (
    <>
      {keys.map((key) => (
        <Link key={key} href={`${base}/${key}`} aria-current={active === key ? "page" : undefined}>
          <Icon name={key === "profile" ? "user" : TABS.find((tab) => tab.key === key)!.icon} />
          {variant === "top" ? t.app.tabs[key] : <span>{t.app.tabs[key]}</span>}
        </Link>
      ))}
    </>
  );
}

/** Reads the URL, so it must render inside Suspense on routes with dynamic params. */
function ActiveTabLinks({ variant }: { variant: "top" | "bottom" }) {
  const { locale } = useI18n();
  const pathname = usePathname();
  const active = [...TABS.map((tab) => tab.key), "profile" as const].find((key) => pathname.startsWith(`/${locale}/${key}`)) ?? null;
  return <TabLinks variant={variant} active={active} />;
}

/** Asks guests to create an account, then brings them back to the page they were on. */
function GuestBar() {
  const { locale, t } = useI18n();
  const { me } = useAppData();
  const pathname = usePathname();
  if (!me?.guest) return null;
  return (
    <div className="guest-bar">
      <div className="wrap">
        <span>{t.auth.guestBanner}</span>
        <Link href={`/${locale}/login?next=${encodeURIComponent(pathname)}`}>{t.auth.guestBannerCta}</Link>
      </div>
    </div>
  );
}

function Avatar() {
  const { locale, t } = useI18n();
  const { me } = useAppData();
  const label = me?.name || me?.email || "";
  return (
    <Link className="avatar" href={`/${locale}/profile`} aria-label={t.app.tabs.profile} title={label || undefined}>
      {me?.avatarUrl ? (
        // eslint-disable-next-line @next/next/no-img-element -- provider avatars come from many hosts
        <img src={me.avatarUrl} alt="" referrerPolicy="no-referrer" />
      ) : (
        (label[0] ?? "?").toUpperCase()
      )}
    </Link>
  );
}

function Shell({ children }: { children: React.ReactNode }) {
  const { locale } = useI18n();
  const base = `/${locale}`;

  return (
    <>
      <header className="app-top">
        <div className="wrap">
          <Brand href={base} withName={false} />
          <nav className="tabs" aria-label="App">
            <Suspense fallback={<TabLinks variant="top" active={null} />}>
              <ActiveTabLinks variant="top" />
            </Suspense>
          </nav>
          <StatusPills />
          <Suspense fallback={null}>
            <LocaleSwitcher />
          </Suspense>
          <Avatar />
        </div>
      </header>
      <Suspense fallback={null}>
        <GuestBar />
      </Suspense>
      <div className="app-main">{children}</div>
      <nav className="tabbar" aria-label="App">
        <Suspense fallback={<TabLinks variant="bottom" active={null} />}>
          <ActiveTabLinks variant="bottom" />
        </Suspense>
      </nav>
    </>
  );
}

export function AppShell({ children }: { children: React.ReactNode }) {
  return (
    <AppDataProvider>
      <Shell>{children}</Shell>
    </AppDataProvider>
  );
}
