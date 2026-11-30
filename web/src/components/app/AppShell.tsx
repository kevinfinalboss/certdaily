"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { localeTags } from "@/i18n/config";
import { Brand } from "@/components/Brand";
import { Icon, type IconName } from "@/components/icons";
import { LocaleSwitcher } from "@/components/LocaleSwitcher";
import { formatNumber } from "@/lib/format";
import { AppDataProvider, useAppData } from "./AppData";

const TABS: { key: "learn" | "review" | "labs" | "leaderboard" | "profile"; icon: IconName }[] = [
  { key: "learn", icon: "map" },
  { key: "review", icon: "review" },
  { key: "labs", icon: "term" },
  { key: "leaderboard", icon: "rank" },
  { key: "profile", icon: "user" },
];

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

function Shell({ children }: { children: React.ReactNode }) {
  const { locale, t } = useI18n();
  const pathname = usePathname();
  const base = `/${locale}`;
  const isActive = (key: string) => pathname.startsWith(`${base}/${key}`);

  return (
    <>
      <header className="app-top">
        <div className="wrap">
          <Brand href={base} withName={false} />
          <nav className="tabs" aria-label="App">
            {TABS.slice(0, 4).map((tab) => (
              <Link key={tab.key} href={`${base}/${tab.key}`} aria-current={isActive(tab.key) ? "page" : undefined}>
                <Icon name={tab.icon} />
                {t.app.tabs[tab.key]}
              </Link>
            ))}
          </nav>
          <StatusPills />
          <LocaleSwitcher />
          <Link className="avatar" href={`${base}/profile`} aria-label={t.app.tabs.profile} aria-current={isActive("profile") ? "page" : undefined}>
            D
          </Link>
        </div>
      </header>
      <div className="app-main">{children}</div>
      <nav className="tabbar" aria-label="App">
        {TABS.map((tab) => (
          <Link key={tab.key} href={`${base}/${tab.key}`} aria-current={isActive(tab.key) ? "page" : undefined}>
            <Icon name={tab.icon} />
            <span>{t.app.tabs[tab.key]}</span>
          </Link>
        ))}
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
