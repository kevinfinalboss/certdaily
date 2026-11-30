"use client";

import { useSyncExternalStore } from "react";
import type { Activity, LabSummary, Track } from "@/lib/api";

const KEY = "cd-current-track";
const EVENT = "cd-current-track";

export type TrackProgress = { passed: number; total: number; pct: number; status: "new" | "active" | "done" };

export function progressOf(track: Track): TrackProgress {
  const lessons = track.units.flatMap((u) => u.lessons);
  const passed = lessons.filter((l) => l.completed).length;
  const total = lessons.length;
  const status = passed === 0 ? "new" : passed === total ? "done" : "active";
  return { passed, total, pct: total ? Math.round((passed / total) * 100) : 0, status };
}

/** Every lab of the track, from its units and the ones not placed in a unit. */
export function labsOf(track: Track): LabSummary[] {
  return [...track.units.flatMap((u) => u.labs ?? []), ...(track.labs ?? [])];
}

let memory: string | null = null;

function read() {
  try {
    return localStorage.getItem(KEY) ?? memory;
  } catch {
    return memory;
  }
}

function subscribe(onChange: () => void) {
  window.addEventListener("storage", onChange);
  window.addEventListener(EVENT, onChange);
  return () => {
    window.removeEventListener("storage", onChange);
    window.removeEventListener(EVENT, onChange);
  };
}

/** The track the learner picked, remembered in this browser until accounts store it. */
export function useChosenTrack() {
  return useSyncExternalStore(subscribe, read, () => null);
}

export function chooseTrack(name: string) {
  memory = name;
  try {
    localStorage.setItem(KEY, name);
  } catch {
    // Private windows can refuse storage; the in-memory choice still applies.
  }
  window.dispatchEvent(new Event(EVENT));
}

/**
 * Picks the track to show on Learn: the learner's choice, else the track of the
 * last lesson they passed, else the first one in progress, else the first one.
 */
export function currentTrack(tracks: Track[], chosen: string | null, activity: Activity | null): Track | undefined {
  const byName = new Map(tracks.map((t) => [t.name, t]));
  if (chosen && byName.has(chosen)) return byName.get(chosen);
  const lessonTrack = new Map(tracks.flatMap((t) => t.units.flatMap((u) => u.lessons.map((l) => [l.name, t] as const))));
  const last = activity?.recent.find((e) => e.kind !== "lab" && lessonTrack.has(e.lesson));
  if (last) return lessonTrack.get(last.lesson);
  return tracks.find((t) => progressOf(t).status === "active") ?? tracks[0];
}
