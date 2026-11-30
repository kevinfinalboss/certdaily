"use client";

import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { LeaderboardTable } from "@/components/LeaderboardTable";
import { ApiDown } from "./panels";

export function LeaderboardPage() {
  const { t } = useI18n();
  const api = useApi();
  const board = useLoad(() => api.leaderboard(), api);
  const p = t.leaderboardPage;

  let resets = "";
  if (board.data) {
    const s = board.data.resetsInSeconds;
    resets = p.resetsIn(Math.floor(s / 86_400), Math.floor((s % 86_400) / 3_600));
  }

  return (
    <>
      <div className="page-title">
        <span className="kicker">leaderboard</span>
        <h1>{p.title}</h1>
        <p>{p.lede}</p>
      </div>
      {board.error && <ApiDown onRetry={board.reload} />}
      <section className="panel" style={{ maxWidth: 720 }}>
        <div className="panel-head">
          <h2>
            <span className="dot" style={{ "--c": "var(--accent)" } as React.CSSProperties} />
            {t.learn.board}
          </h2>
          <span className="mono">{resets}</span>
        </div>
        <div className="panel-body">
          {board.data === null && !board.error && <p className="loading">{t.app.loading}</p>}
          {board.data?.entries.length === 0 && <p className="empty-state">{p.empty}</p>}
          {board.data && board.data.entries.length > 0 && <LeaderboardTable rows={board.data.entries} t={t} promotionAfter={5} />}
        </div>
      </section>
    </>
  );
}
