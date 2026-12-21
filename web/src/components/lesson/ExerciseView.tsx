"use client";

import { useState } from "react";
import type { Exercise, Solution, Submission } from "@/lib/api";
import type { Dictionary } from "@/i18n/dictionaries";
import { sfx } from "@/lib/sound";
import {
  BugExercise,
  BuildExercise,
  ChoiceExercise,
  CommandExercise,
  FillExercise,
  MatchExercise,
  MultiExercise,
  OrderExercise,
  SelectExercise,
  YesNoExercise,
  type Selection,
  type Verdict,
} from "./exercises";

export const EMPTY_SELECTION: Selection = { choice: null, built: [], text: "", pairs: [], yes: [] };

/** Whether a selection answers every part of the exercise, so it can be checked or counted as answered. */
export function isComplete(ex: Exercise, s: Selection): boolean {
  switch (ex.type) {
    case "card":
      return false;
    case "build":
      return s.built.length > 0;
    case "multi":
      return s.built.length === (ex.choose ?? 0);
    case "order":
      return s.built.length === (ex.items?.length ?? 0);
    case "match":
      return (ex.items ?? []).every((_, i) => s.pairs[i] !== null && s.pairs[i] !== undefined);
    case "yesno":
      return (ex.statements ?? []).every((_, i) => typeof s.yes[i] === "boolean");
    case "command":
      return s.text.trim() !== "";
    default:
      return s.choice !== null;
  }
}

/** The answer to send to the API for a selection. */
export function toSubmission(ex: Exercise, s: Selection): Submission {
  switch (ex.type) {
    case "build":
      return { tokens: s.built.map((i) => ex.tokens![i]) };
    case "command":
      return { text: s.text };
    case "multi":
    case "order":
      return { choices: s.built };
    case "match":
      return { pairs: s.pairs.map((p) => p ?? -1) };
    case "yesno":
      return { yes: s.yes.map(Boolean) };
    default:
      return { choice: s.choice ?? undefined };
  }
}

/** The selection a saved answer stands for, to resume a simulado. */
export function fromSubmission(ex: Exercise, sub: Submission | undefined): Selection {
  if (!sub) return EMPTY_SELECTION;
  const s = { ...EMPTY_SELECTION };
  if (ex.type === "build") {
    const used = new Set<number>();
    s.built = (sub.tokens ?? []).flatMap((tok) => {
      const i = (ex.tokens ?? []).findIndex((t, k) => t === tok && !used.has(k));
      if (i < 0) return [];
      used.add(i);
      return [i];
    });
  } else if (ex.type === "multi" || ex.type === "order") s.built = sub.choices ?? [];
  else if (ex.type === "match") s.pairs = (sub.pairs ?? []).map((p) => (p < 0 ? null : p));
  else if (ex.type === "yesno") s.yes = sub.yes ?? [];
  else if (ex.type === "command") s.text = sub.text ?? "";
  else s.choice = sub.choice ?? null;
  return s;
}

/** Picks option i of a multi exercise; picking one more than asked drops the oldest pick. */
export function toggleMulti(s: Selection, i: number, choose: number): Selection {
  if (s.built.includes(i)) return { ...s, built: s.built.filter((x) => x !== i) };
  const built = [...s.built, i];
  return { ...s, built: built.length > choose ? built.slice(1) : built };
}

/** The right answer of an exercise as text, to show after grading. */
export function expectedAnswer(ex: Exercise, s: Solution, t: Dictionary) {
  switch (ex.type) {
    case "choice":
      return `\`${ex.options?.[s.choice ?? 0]}\``;
    case "fill":
      return `\`${[ex.before, ex.options?.[s.choice ?? 0], ex.after].filter(Boolean).join(" ")}\``;
    case "build":
      return `\`${s.tokens?.join(" ")}\``;
    case "bug":
      return t.lesson.line((s.choice ?? 0) + 1);
    case "command":
      return `\`${s.command ?? ""}\``;
    case "card":
      return ex.back ?? "";
    case "select":
      return [ex.before, `**${ex.options?.[s.choice ?? 0]}**`, ex.after].filter(Boolean).join(" ");
    case "multi":
      return (s.choices ?? []).map((i) => ex.options?.[i]).join(" · ");
    case "order":
      return (s.choices ?? []).map((i, pos) => `${pos + 1}. ${ex.items?.[i]}`).join("  ");
    case "match":
      return (s.pairs ?? []).map((o, i) => `${ex.items?.[i]} → ${ex.options?.[o]}`).join(" · ");
    case "yesno":
      return (s.yes ?? []).map((y, i) => `${ex.statements?.[i]}: ${y ? t.lesson.exam.yes : t.lesson.exam.no}`).join(" · ");
  }
}

type Props = {
  exercise: Exercise;
  selection: Selection;
  /** Called with the new selection; not called while locked. */
  onChange: (s: Selection) => void;
  verdict: Verdict;
  /** No more changes, as after checking an answer. */
  locked?: boolean;
  /** Display order of options (or of items, for order exercises). */
  order?: number[];
  /** Display order of build tokens. */
  tokenOrder?: number[];
};

/**
 * Draws a graded exercise of any type except flashcards, with its handlers.
 * Remount it with a key per exercise, since it keeps the match row in focus.
 */
export function ExerciseView({ exercise: ex, selection, onChange, verdict, locked = false, order, tokenOrder }: Props) {
  const [matchRow, setMatchRow] = useState(0);
  const set = (s: Selection, sound = true) => {
    if (locked) return;
    if (sound) sfx.tap();
    onChange(s);
  };
  const choose = (i: number) => set({ ...selection, choice: i });
  const clear = () => set(EMPTY_SELECTION, false);

  switch (ex.type) {
    case "choice":
      return <ChoiceExercise exercise={ex} selection={selection} verdict={verdict} order={order} onChoose={choose} />;
    case "fill":
      return <FillExercise exercise={ex} selection={selection} verdict={verdict} order={order} onChoose={choose} onClear={clear} />;
    case "select":
      return <SelectExercise exercise={ex} selection={selection} verdict={verdict} order={order} onChoose={choose} onClear={clear} />;
    case "bug":
      return <BugExercise exercise={ex} selection={selection} verdict={verdict} onChoose={choose} />;
    case "build":
      return (
        <BuildExercise
          exercise={ex}
          selection={selection}
          verdict={verdict}
          order={tokenOrder ?? []}
          onAdd={(i) => set({ ...selection, built: [...selection.built, i] })}
          onRemove={(pos) => set({ ...selection, built: selection.built.filter((_, p) => p !== pos) })}
        />
      );
    case "multi":
      return (
        <MultiExercise
          exercise={ex}
          selection={selection}
          verdict={verdict}
          order={order}
          onToggle={(i) => set(toggleMulti(selection, i, ex.choose ?? 0))}
        />
      );
    case "yesno":
      return (
        <YesNoExercise
          exercise={ex}
          selection={selection}
          verdict={verdict}
          onAnswer={(row, v) => {
            const yes = [...selection.yes];
            yes[row] = v;
            set({ ...selection, yes });
          }}
        />
      );
    case "match":
      return (
        <MatchExercise
          exercise={ex}
          selection={selection}
          verdict={verdict}
          order={order}
          active={matchRow}
          onActivate={(row) => !locked && setMatchRow(row)}
          onPlace={(row, option) => {
            if (locked) return;
            const items = ex.items?.length ?? 0;
            const pairs = [...selection.pairs];
            pairs[row] = option;
            // Move on to the next item still without an option.
            const nextEmpty = Array.from({ length: items }, (_, k) => (row + 1 + k) % items).find(
              (k) => pairs[k] === null || pairs[k] === undefined,
            );
            if (nextEmpty !== undefined) setMatchRow(nextEmpty);
            set({ ...selection, pairs });
          }}
          onClear={(row) => {
            if (locked) return;
            const pairs = [...selection.pairs];
            pairs[row] = null;
            setMatchRow(row);
            set({ ...selection, pairs }, false);
          }}
        />
      );
    case "order":
      return (
        <OrderExercise
          exercise={ex}
          selection={selection}
          verdict={verdict}
          order={order}
          onAdd={(i) => !selection.built.includes(i) && set({ ...selection, built: [...selection.built, i] })}
          onRemove={(pos) => set({ ...selection, built: selection.built.filter((_, p) => p !== pos) })}
        />
      );
    case "command":
      return <CommandExercise exercise={ex} selection={selection} verdict={verdict} onType={(text) => set({ ...selection, text }, false)} />;
    default:
      return null;
  }
}
