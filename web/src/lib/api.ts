export type ExerciseType = "choice" | "fill" | "build" | "bug";

export type Exercise = {
  id: string;
  type: ExerciseType;
  prompt: string;
  code?: string;
  before?: string;
  after?: string;
  options?: string[];
  tokens?: string[];
  file?: string;
  lines?: string[];
};

export type Lesson = {
  name: string;
  title: string;
  track: string;
  unit: string;
  exercises: Exercise[];
};

export type LessonSummary = { name: string; title: string; exerciseCount: number; completed: boolean };
export type Unit = { id: string; title: string; description?: string; lessons: LessonSummary[] };
export type Track = { name: string; title: string; description?: string; level: string; units: Unit[] };

export type Today = { xp: number; goalXp: number; lessons: number };
export type Me = {
  id: string;
  xp: number;
  streak: number;
  longestStreak: number;
  practicedToday: boolean;
  today?: Today;
};

export type Activity = {
  days: { date: string; xp: number }[];
  recent: { lesson: string; title: string; xp: number; completedAt: string }[];
};

export type Leaderboard = {
  entries: { rank: number; user: string; xp: number; me: boolean }[];
  resetsAt: string;
  resetsInSeconds: number;
};

export type Submission = { choice?: number; tokens?: string[] };
export type Solution = { choice?: number; tokens?: string[]; explanation?: string };
export type AnswerResult = { correct: boolean; solution: Solution };

export type Score = {
  base: number;
  perfectBonus: number;
  comboBonus: number;
  total: number;
  attempts: number;
  mistakes: number;
  maxCombo: number;
  accuracy: number;
};
export type Completion = { score: Score; durationSeconds: number; streakExtended: boolean; me: Me };

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

async function call<T>(path: string, locale: string, init?: RequestInit): Promise<T> {
  const sep = path.includes("?") ? "&" : "?";
  const res = await fetch(`/api/v1${path}${sep}locale=${encodeURIComponent(locale)}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...init?.headers },
    cache: "no-store",
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new ApiError(res.status, body.error ?? `Error ${res.status}`);
  return body as T;
}

/** API client bound to the learner's locale, so content comes back translated. */
export function apiFor(locale: string) {
  return {
    me: () => call<Me>("/me", locale),
    activity: () => call<Activity>("/me/activity", locale),
    leaderboard: () => call<Leaderboard>("/leaderboard", locale),
    tracks: () => call<{ tracks: Track[] }>("/tracks", locale).then((r) => r.tracks),
    startAttempt: (lesson: string) =>
      call<{ attemptId: string; lesson: Lesson }>(`/lessons/${encodeURIComponent(lesson)}/attempts`, locale, {
        method: "POST",
      }),
    answer: (attemptId: string, exerciseId: string, submission: Submission) =>
      call<AnswerResult>(`/attempts/${attemptId}/answers`, locale, {
        method: "POST",
        body: JSON.stringify({ exerciseId, ...submission }),
      }),
    complete: (attemptId: string) => call<Completion>(`/attempts/${attemptId}/complete`, locale, { method: "POST" }),
  };
}
