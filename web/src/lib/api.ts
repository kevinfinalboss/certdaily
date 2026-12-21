export type ExerciseType = "choice" | "fill" | "build" | "bug" | "command" | "card" | "multi" | "yesno" | "match" | "order" | "select";

export type Exercise = {
  id: string;
  type: ExerciseType;
  prompt: string;
  code?: string;
  before?: string;
  after?: string;
  options?: string[];
  /** How many options a multi exercise wants picked. */
  choose?: number;
  /** Statements to answer yes or no to (yesno). */
  statements?: string[];
  /** Items to match to options (match) or to put in order (order). */
  items?: string[];
  tokens?: string[];
  file?: string;
  lines?: string[];
  /** The answer side of a flashcard (card). */
  back?: string;
  /** The manual page (concept) learners can open while answering. */
  manual?: string;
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
/** The round of exercises that closes a module of a certification track. */
export type CheckpointState = {
  /** Every lesson of the module is done. */
  ready: boolean;
  passed: boolean;
  passedAt?: string;
  size: number;
  passPercent: number;
};
/** A unit holds, in order, the concepts to read, the lessons to practice and the labs to apply them. */
export type Unit = {
  id: string;
  title: string;
  description?: string;
  concepts: ConceptSummary[];
  lessons: LessonSummary[];
  labs: LabSummary[];
  /** In a certification track: the share of the exam the module covers, in percent. */
  weight?: number;
  /** In a certification track: an earlier module is not complete yet. */
  locked?: boolean;
  checkpoint?: CheckpointState;
};
/** The exam a certification track prepares for. */
export type Certification = { code: string; issuer: string; guideUrl?: string; guideVersion?: string; earnedAt?: string };
/** labs holds the labs of the track that are not placed in a unit. */
export type Track = {
  name: string;
  title: string;
  description?: string;
  level: string;
  units: Unit[];
  labs: LabSummary[];
  certification?: Certification;
};

export type Today = { xp: number; goalXp: number; lessons: number; labs: number };
export type Me = {
  id: string;
  /** "single": a personal install with no sign-in, where the visitor is always the owner. */
  mode: "single" | "multi";
  /** A guest practices lessons without an account; labs and the leaderboard need one. */
  guest: boolean;
  name?: string;
  email?: string;
  avatarUrl?: string;
  xp: number;
  streak: number;
  longestStreak: number;
  practicedToday: boolean;
  today?: Today;
};

export type Activity = {
  days: { date: string; xp: number }[];
  recent: { kind: "lesson" | "lab" | "review" | "checkpoint" | "exam"; lesson: string; title: string; xp: number; completedAt: string }[];
};

/** Today's review queue: due exercises, how many the next shift asks and when more come due. */
export type ShiftStatus = { due: number; size: number; doneToday: boolean; nextDue?: string };

export type Leaderboard = {
  entries: { rank: number; user: string; xp: number; me: boolean }[];
  resetsAt: string;
  resetsInSeconds: number;
};

/** How well a learner remembered a flashcard. */
export type Recall = "again" | "hard" | "good" | "easy";
export type Submission = {
  choice?: number;
  /** multi: the picked options; order: the item indexes in order. */
  choices?: number[];
  /** match: the option index for each item. */
  pairs?: number[];
  /** yesno: the answer to each statement. */
  yes?: boolean[];
  tokens?: string[];
  text?: string;
  recall?: Recall;
};
export type Solution = {
  choice?: number;
  choices?: number[];
  pairs?: number[];
  yes?: boolean[];
  tokens?: string[];
  command?: string;
  explanation?: string;
};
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

export type CheckpointResult = {
  correct: number;
  total: number;
  passed: boolean;
  passPercent: number;
  xpAwarded: number;
  durationSeconds: number;
  streakExtended: boolean;
  me: Me;
};

/** The practice exam of a certification track and the learner's past ones. */
export type ExamInfo = {
  questions: number;
  /** How many questions exams draw from. */
  pool: number;
  minutes: number;
  passScore: number;
  maxScore: number;
  open?: { id: string; secondsLeft: number };
  history: { id: string; score: number; passed: boolean; completedAt: string }[];
};

export type ExamQuestion = {
  unit: string;
  exercise: Exercise;
  submission?: Submission;
  flagged: boolean;
  /** Set once the exam is over. */
  points: number;
  maxPoints?: number;
  solution?: Solution;
};

export type ExamResult = {
  score: number;
  passed: boolean;
  passScore: number;
  maxScore: number;
  xpAwarded: number;
  durationSeconds: number;
  units: { id: string; title: string; points: number; maxPoints: number }[];
};

/** A practice exam. result is set once it is over, and then questions carry their solutions. */
export type Exam = { id: string; track: string; title: string; secondsLeft: number; questions: ExamQuestion[]; result?: ExamResult };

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

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    ...init,
    headers: { "Content-Type": "application/json", ...init?.headers },
    cache: "no-store",
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new ApiError(res.status, body.error ?? `Error ${res.status}`, body);
  if (res.status === 204) return undefined as T;
  return body as T;
}

let guestStart: Promise<void> | null = null;

/** Starts a guest session once, however many calls find themselves signed out at the same time. */
function startGuest(): Promise<void> {
  guestStart ??= request<void>("/api/v1/auth/guest", { method: "POST" }).finally(() => {
    guestStart = null;
  });
  return guestStart;
}

async function call<T>(path: string, locale: string, init?: RequestInit): Promise<T> {
  const sep = path.includes("?") ? "&" : "?";
  const url = `/api/v1${path}${sep}locale=${encodeURIComponent(locale)}`;
  try {
    return await request<T>(url, init);
  } catch (e) {
    // A visitor without a session becomes a guest, so the first lesson needs no sign-up.
    if (!(e instanceof ApiError) || e.status !== 401 || e.body.code !== "unauthenticated") throw e;
    await startGuest();
    return request<T>(url, init);
  }
}

/** Sign-in calls. They never start a guest session on their own. */
export const auth = {
  requestLink: (email: string, next: string, locale: string) =>
    request<void>("/api/v1/auth/email", { method: "POST", body: JSON.stringify({ email, next, locale }) }),
  verifyLink: (token: string, locale: string) =>
    request<void>("/api/v1/auth/email/verify", { method: "POST", body: JSON.stringify({ token, locale }) }),
  logout: () => request<void>("/api/v1/auth/logout", { method: "POST" }),
};

/** Optional emails a learner can turn off. All are on by default. */
export type EmailPrefs = { streakRisk: boolean; streakLost: boolean; weekly: boolean; reviewDue: boolean };
export type EmailKind = "streak_risk" | "streak_lost" | "weekly" | "review_due";

export const emailLinks = {
  /** Turns off one optional email, or all of them without a kind, with the token from an email. */
  unsubscribe: (token: string, kind?: string) =>
    request<void>(`/api/v1/emails/unsubscribe?${new URLSearchParams({ token, ...(kind ? { kind } : {}) })}`, { method: "POST" }),
};

/** Keeps a redirect after sign-in on this site, like the API does. */
export function safeNext(next: string | null | undefined, fallback: string): string {
  if (!next || !next.startsWith("/") || next.startsWith("//") || next.includes("\\") || /[\u0000-\u001f]/.test(next)) return fallback;
  return next;
}

/** API client bound to the learner's locale, so content comes back translated. */
export function apiFor(locale: string) {
  return {
    me: () => call<Me>("/me", locale),
    rename: (name: string) => call<Me>("/me", locale, { method: "PATCH", body: JSON.stringify({ name }) }),
    emailPrefs: () => call<EmailPrefs>("/me/emails", locale),
    setEmailPrefs: (p: EmailPrefs) => call<EmailPrefs>("/me/emails", locale, { method: "PUT", body: JSON.stringify(p) }),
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
    startCheckpoint: (track: string, unit: string) =>
      call<{ attemptId: string; lesson: Lesson; passPercent: number }>(
        `/tracks/${encodeURIComponent(track)}/units/${encodeURIComponent(unit)}/checkpoints`,
        locale,
        { method: "POST" },
      ),
    answerCheckpoint: (id: string, exerciseId: string, submission: Submission) =>
      call<AnswerResult>(`/checkpoints/${id}/answers`, locale, {
        method: "POST",
        body: JSON.stringify({ exerciseId, ...submission }),
      }),
    completeCheckpoint: (id: string) => call<CheckpointResult>(`/checkpoints/${id}/complete`, locale, { method: "POST" }),
    exams: (track: string) => call<ExamInfo>(`/tracks/${encodeURIComponent(track)}/exams`, locale),
    startExam: (track: string) => call<{ id: string }>(`/tracks/${encodeURIComponent(track)}/exams`, locale, { method: "POST" }),
    exam: (id: string) => call<Exam>(`/exams/${encodeURIComponent(id)}`, locale),
    answerExam: (id: string, exerciseId: string, submission: Submission | null, flagged: boolean) =>
      call<void>(`/exams/${encodeURIComponent(id)}/answers`, locale, {
        method: "PUT",
        body: JSON.stringify({ exerciseId, submission, flagged }),
      }),
    completeExam: (id: string) => call<Exam>(`/exams/${encodeURIComponent(id)}/complete`, locale, { method: "POST" }),
    labs: () => call<{ labs: LabSummary[]; active: LabSession | null }>("/labs", locale),
    startLab: (lab: string) => call<LabSession>(`/labs/${encodeURIComponent(lab)}/sessions`, locale, { method: "POST" }),
    labSession: (id: string) => call<LabSession>(`/lab-sessions/${encodeURIComponent(id)}`, locale),
    checkLab: (id: string) => call<LabSession>(`/lab-sessions/${encodeURIComponent(id)}/check`, locale, { method: "POST" }),
    endLab: (id: string) => call<void>(`/lab-sessions/${encodeURIComponent(id)}`, locale, { method: "DELETE" }),
  };
}
