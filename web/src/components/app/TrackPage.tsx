"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useI18n } from "@/i18n/I18nProvider";
import { useApi, useLoad } from "@/lib/useApi";
import { chooseTrack, currentTrack, progressOf, useChosenTrack } from "@/lib/tracks";
import { ExamPanel } from "./ExamPanel";
import { ApiDown } from "./panels";
import { TrackHeader, TrackPipeline } from "./TrackPipeline";

export function TrackPage({ name }: { name: string }) {
  const { locale, t } = useI18n();
  const api = useApi();
  const router = useRouter();
  const tracks = useLoad(() => api.tracks(), api);
  const activity = useLoad(() => api.activity(), api);
  const chosen = useChosenTrack();

  const track = tracks.data?.find((x) => x.name === name);
  const current = tracks.data ? currentTrack(tracks.data, chosen, activity.data) : undefined;

  if (tracks.error) return <ApiDown onRetry={tracks.reload} />;
  if (tracks.data === null) return <p className="loading">{t.app.loading}</p>;
  if (!track) {
    return (
      <div className="notice">
        <span className="dot" style={{ "--c": "var(--fail)" } as React.CSSProperties} />
        <div className="empty-state">
          <span>{t.tracks.notFound}</span>
          <Link className="btn sm" href={`/${locale}/tracks`}>
            {t.tracks.browse}
          </Link>
        </div>
      </div>
    );
  }

  const p = progressOf(track);
  const isCurrent = current?.name === track.name;

  return (
    <div className="track-page">
      <TrackHeader track={track}>
        <div className="track-actions">
          {isCurrent ? (
            <span className="pill">
              <span className="dot" style={{ "--c": "var(--run)" } as React.CSSProperties} />
              {t.tracks.currentTag}
            </span>
          ) : (
            <button className="btn ghost sm" onClick={() => chooseTrack(track.name)}>
              {t.tracks.makeCurrent}
            </button>
          )}
          <button
            className="btn sm"
            onClick={() => {
              chooseTrack(track.name);
              router.push(`/${locale}/learn`);
            }}
          >
            {p.status === "new" ? t.tracks.start : p.status === "done" ? t.tracks.review : t.tracks.continue}
          </button>
        </div>
      </TrackHeader>
      {track.certification && <ExamPanel track={track} />}
      <TrackPipeline track={track} activity={activity.data} />
    </div>
  );
}
