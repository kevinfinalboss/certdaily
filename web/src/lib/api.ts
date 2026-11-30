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
  /** In a review shift, the title of the lesson the exercise comes from. */
  source?: string;
};

export type Link = { name: string; title: string };

export type Lesson = {
  name: string;
  title: string;
  track: string;
  unit: string;
  concepts: Link[];
  exercises: Exercise[];
};

export type LessonSummary = { name: string; title: string; exerciseCount: number; completed: boolean };
export type ConceptSummary = { name: string; title: string; summary: string; readingMinutes: number; read: boolean };
export type Concept = ConceptSummary & {
  body: string;
  track: Link;
  unit: Link;
  related: ConceptSummary[];
  lessons: LessonSummary[];
  labs: LabSummary[];
};
/** A unit holds, in order, the concepts to read, the lessons to practice and the labs to apply them. */
export type Unit = {
  id: string;
  title: string;
  description?: string;
  concepts: ConceptSummary[];
  lessons: LessonSummary[];
  labs: LabSummary[];
};
/** labs holds the labs of the track that are not placed in a unit. */
export type Track = { name: string; title: string; description?: string; level: string; units: Unit[]; labs: LabSummary[] };

export type Today = { xp: number; goalXp: number; lessons: number; labs: number };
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
  recent: { kind: "lesson" | "lab" | "review"; lesson: string; title: string; xp: number; completedAt: string }[];
};

/** Today's review queue: due exercises, how many the next shift asks and when more come due. */
export type ShiftStatus = { due: number; size: number; doneToday: boolean; nextDue?: string };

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
/** How a completion was paid: full XP the first time, less on a later day, none again the same day. */
export type Reward = "first" | "review" | "practice";
export type Completion = { score: Score; xpAwarded: number; reward: Reward; durationSeconds: number; streakExtended: boolean; me: Me };

export type LabSummary = { name: string; title: string; summary?: string; track?: string; minutes: number; xp: number; passed: boolean };

export type LabPhase = "Pending" | "Provisioning" | "Ready" | "Checking" | "Passed" | "Expired" | "Failed";

export type LabSession = {
  id: string;
  lab: string;
  title: string;
  instructions: string;
  phase: LabPhase;
  expiresAt?: string;
  secondsLeft: number;
  previewUrl?: string;
  checks: { id: string; title: string; passed: boolean | null; message?: string }[];
  checking: boolean;
  xp: number;
  xpAwarded?: number;
  reward?: Reward;
  concepts: Link[];
};

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public body: Record<string, unknown> = {},
  ) {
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
  if (!res.ok) throw new ApiError(res.status, body.error ?? `Error ${res.status}`, body);
  if (res.status === 204) return undefined as T;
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
    concept: (name: string) => call<Concept>(`/concepts/${encodeURIComponent(name)}`, locale),
    readConcept: (name: string) => call<void>(`/concepts/${encodeURIComponent(name)}/read`, locale, { method: "POST" }),
    shift: () => call<ShiftStatus>("/shift", locale),
    startShift: () => call<{ attemptId: string; lesson: Lesson }>("/shifts", locale, { method: "POST" }),
    answerShift: (shiftId: string, exerciseId: string, submission: Submission) =>
      call<AnswerResult>(`/shifts/${shiftId}/answers`, locale, {
        method: "POST",
        body: JSON.stringify({ exerciseId, ...submission }),
      }),
    completeShift: (shiftId: string) => call<Completion>(`/shifts/${shiftId}/complete`, locale, { method: "POST" }),
    labs: () => call<{ labs: LabSummary[]; active: LabSession | null }>("/labs", locale),
    startLab: (lab: string) => call<LabSession>(`/labs/${encodeURIComponent(lab)}/sessions`, locale, { method: "POST" }),
    labSession: (id: string) => call<LabSession>(`/lab-sessions/${encodeURIComponent(id)}`, locale),
    checkLab: (id: string) => call<LabSession>(`/lab-sessions/${encodeURIComponent(id)}/check`, locale, { method: "POST" }),
    endLab: (id: string) => call<void>(`/lab-sessions/${encodeURIComponent(id)}`, locale, { method: "DELETE" }),
  };
}
