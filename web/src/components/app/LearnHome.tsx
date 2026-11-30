"use client";

import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { currentTrack, labsOf, useChosenTrack } from "@/lib/tracks";
import { useAppData } from "./AppData";
import { ActivityPanel, ApiDown, BoardPanel, DailyJobsPanel, TodayPanel, UpsellPanel } from "./panels";
import { TrackHeader, TrackPipeline } from "./TrackPipeline";
import { TrackSwitcher } from "./TrackSwitcher";

export function LearnHome() {
  const { t } = useI18n();
  const api = useApi();
  const { me, reloadMe } = useAppData();
  const tracks = useLoad(() => api.tracks(), api);
  const activity = useLoad(() => api.activity(), api);
  const board = useLoad(() => api.leaderboard(), api);
  const labs = useLoad(() => api.labs(), api);
  const chosen = useChosenTrack();

  const track = tracks.data ? currentTrack(tracks.data, chosen, activity.data) : undefined;

  return (
    <div className="app-grid">
      <main>
        {tracks.error && (
          <ApiDown
            onRetry={() => {
              tracks.reload();
              activity.reload();
              board.reload();
              labs.reload();
              reloadMe();
            }}
          />
        )}
        {!tracks.error && tracks.data === null && <p className="loading">{t.app.loading}</p>}
        {tracks.data?.length === 0 && <p className="notice">{t.learn.empty}</p>}
        {track && tracks.data && (
          <>
            <TrackSwitcher tracks={tracks.data} current={track} />
            <TrackHeader track={track} />
            <TrackPipeline track={track} activity={activity.data} labs={labsOf(track, labs.data?.labs)} />
          </>
        )}
      </main>
      <aside className="side-col" aria-label={t.learn.today}>
        <TodayPanel me={me} />
        <DailyJobsPanel me={me} />
        <BoardPanel board={board.data} />
        <ActivityPanel activity={activity.data} />
        <UpsellPanel />
      </aside>
    </div>
  );
}
