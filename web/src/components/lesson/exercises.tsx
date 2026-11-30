"use client";

import type { Exercise } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";

export type Verdict = "ok" | "bad" | null;

export type Selection = { choice: number | null; built: number[] };

type Props = {
  exercise: Exercise;
  selection: Selection;
  verdict: Verdict;
  onChoose: (i: number) => void;
};

export function ChoiceExercise({ exercise, selection, verdict, onChoose }: Props) {
  const mono = exercise.options?.every((o) => /^[a-z-]+( |$)/.test(o) && o.length < 40) ?? false;
  return (
    <>
      {exercise.code && (
        <div className="codeblock">
          <span className="ps">$ </span>
          {exercise.code}
        </div>
      )}
      <div className="options">
        {exercise.options?.map((o, i) => {
          const state = selection.choice === i ? (verdict ?? "sel") : "";
          return (
            <button key={i} className={`opt ${mono ? "mono" : ""} ${state}`} onClick={() => onChoose(i)}>
              <span className="key">{i + 1}</span>
              <span className="label">{o}</span>
            </button>
          );
        })}
      </div>
    </>
  );
}

export function FillExercise({ exercise, selection, verdict, onChoose, onClear }: Props & { onClear: () => void }) {
  const { t } = useI18n();
  const picked = selection.choice;
  const slotState = verdict ?? (picked !== null ? "filled" : "");
  return (
    <>
      <div className="codeblock fill-line">
        <span className="ps">$ </span>
        {exercise.before}{" "}
        <button
          key={picked ?? "empty"}
          className={`slot ${slotState}`}
          onClick={onClear}
          aria-label={picked !== null ? t.lesson.remove(exercise.options?.[picked] ?? "") : t.lesson.emptySlot}
        >
          {picked !== null ? exercise.options?.[picked] : " "}
        </button>{" "}
        {exercise.after}
      </div>
      <div className="chips">
        {exercise.options?.map((o, i) => (
          <button key={i} className={`chip ${picked === i ? "used" : ""}`} onClick={() => onChoose(i)}>
            {o}
          </button>
        ))}
      </div>
    </>
  );
}

export function BuildExercise({
  exercise,
  selection,
  verdict,
  order,
  onAdd,
  onRemove,
}: Omit<Props, "onChoose"> & { order: number[]; onAdd: (i: number) => void; onRemove: (pos: number) => void }) {
  const tokens = exercise.tokens ?? [];
  return (
    <>
      <div className={`answer-line ${verdict ?? ""}`}>
        <span className="ps">$</span>
        {selection.built.map((ti, pos) => (
          <button
            key={`${ti}-${pos}`}
            className={`chip ${pos === selection.built.length - 1 ? "in" : ""}`}
            onClick={() => onRemove(pos)}
          >
            {tokens[ti]}
          </button>
        ))}
      </div>
      <div className="chips">
        {order.map((ti) => (
          <button key={ti} className={`chip ${selection.built.includes(ti) ? "used" : ""}`} onClick={() => onAdd(ti)}>
            {tokens[ti]}
          </button>
        ))}
      </div>
    </>
  );
}

export function BugExercise({ exercise, selection, verdict, onChoose }: Props) {
  return (
    <div className="bugfile">
      {exercise.file && <div className="bugfile-head">{exercise.file}</div>}
      {exercise.lines?.map((l, i) => {
        const state = selection.choice === i ? (verdict ?? "sel") : "";
        return (
          <button key={i} className={`line ${state}`} onClick={() => onChoose(i)}>
            <span className="ln">{i + 1}</span>
            {l}
          </button>
        );
      })}
    </div>
  );
}
