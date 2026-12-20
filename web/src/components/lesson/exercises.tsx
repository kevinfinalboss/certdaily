"use client";

import type { Exercise } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { RichText } from "@/components/RichText";

export type Verdict = "ok" | "bad" | null;

export type Selection = { choice: number | null; built: number[]; text: string };

type Props = {
  exercise: Exercise;
  selection: Selection;
  verdict: Verdict;
  onChoose: (i: number) => void;
};

const looksLikeCode = (s: string) => /^[a-z0-9_./:-]+( [-a-z0-9_./:="]+)*$/.test(s) || s.startsWith("-");

function Term({ title, children, className = "" }: { title: string; children: React.ReactNode; className?: string }) {
  return (
    <div className={`term ${className}`}>
      <div className="term-head">
        <i />
        <i />
        <i />
        <span>{title}</span>
      </div>
      {children}
    </div>
  );
}

/** Option indexes in display order; selections always use the original index. */
function displayOrder(count: number, order?: number[]) {
  return order && order.length === count ? order : Array.from({ length: count }, (_, i) => i);
}

export function ChoiceExercise({ exercise, selection, verdict, order, onChoose }: Props & { order?: number[] }) {
  const options = exercise.options ?? [];
  const mono = options.every(looksLikeCode);
  return (
    <>
      {exercise.code &&
        (exercise.code.includes("\n") ? (
          // A manifest or a file: shown as it is, not as a command line.
          <Term title={exercise.file ?? "yaml"}>
            <div className="lbody">
              <pre className="lcode solo">{exercise.code}</pre>
            </div>
          </Term>
        ) : (
          <Term title="bash">
            <div className="lbody">
              <div className="lcmd">
                <span className="g">$</span> {exercise.code}
              </div>
            </div>
          </Term>
        ))}
      <div className="options">
        {displayOrder(options.length, order).map((i, pos) => {
          const state = selection.choice === i ? (verdict ?? "sel") : "";
          return (
            <button key={i} className={`opt ${mono ? "mono" : ""} ${state}`} onClick={() => onChoose(i)}>
              <span className="key">{pos + 1}</span>
              <span className="label">
                <RichText text={options[i]} />
              </span>
            </button>
          );
        })}
      </div>
    </>
  );
}

export function FillExercise({
  exercise,
  selection,
  verdict,
  order,
  onChoose,
  onClear,
}: Props & { order?: number[]; onClear: () => void }) {
  const { t } = useI18n();
  const picked = selection.choice;
  const slot = verdict ?? (picked !== null ? "filled" : "empty");
  return (
    <Term title="bash">
      <div className="lbody">
        <div className="lcmd">
          <span className="g">$</span> {exercise.before}{" "}
          <button
            key={picked ?? "empty"}
            className={`slot ${slot}`}
            onClick={onClear}
            aria-label={picked !== null ? t.lesson.remove(exercise.options?.[picked] ?? "") : t.lesson.emptySlot}
          >
            {picked !== null ? exercise.options?.[picked] : ""}
          </button>{" "}
          {exercise.after}
        </div>
      </div>
      <div className="ltray">
        {displayOrder(exercise.options?.length ?? 0, order).map((i, pos) => (
          <button key={i} className={`keycap ${picked === i ? "used" : ""}`} onClick={() => onChoose(i)}>
            <small>{pos + 1}</small>
            {exercise.options![i]}
          </button>
        ))}
      </div>
    </Term>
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
    <Term title="bash">
      <div className="lbody">
        <div className="lcmd">
          <span className="g">$</span>{" "}
          <span className={`built ${verdict ?? ""}`}>
            {selection.built.map((ti, pos) => (
              <button key={`${ti}-${pos}`} className="keycap" onClick={() => onRemove(pos)}>
                {tokens[ti]}
              </button>
            ))}
          </span>
        </div>
      </div>
      <div className="ltray">
        {order.map((ti) => (
          <button key={ti} className={`keycap ${selection.built.includes(ti) ? "used" : ""}`} onClick={() => onAdd(ti)}>
            {tokens[ti]}
          </button>
        ))}
      </div>
    </Term>
  );
}

export function BugExercise({ exercise, selection, verdict, onChoose }: Props) {
  return (
    <Term title={exercise.file ?? "file"} className="editor">
      <div className="lbody">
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
    </Term>
  );
}

/** Type the command, as in a real terminal. Enter checks the answer. */
export function CommandExercise({
  exercise,
  selection,
  verdict,
  onType,
}: Omit<Props, "onChoose"> & { onType: (text: string) => void }) {
  const { t } = useI18n();
  return (
    <Term title="bash">
      <div className="lbody">
        {exercise.code && <pre className="lcode">{exercise.code}</pre>}
        <label className={`lcmd ltype ${verdict ?? ""}`}>
          <span className="g">$</span>
          <input
            value={selection.text}
            onChange={(e) => onType(e.target.value)}
            readOnly={verdict !== null}
            aria-label={t.lesson.typeCommand}
            placeholder={t.lesson.typeCommand}
            autoFocus
            spellCheck={false}
            autoCapitalize="off"
            autoCorrect="off"
            autoComplete="off"
            maxLength={300}
          />
        </label>
      </div>
    </Term>
  );
}

/** A flashcard: the prompt is the front; flipping shows the back, then the learner rates their recall. */
export function CardExercise({ exercise, flipped, onFlip }: { exercise: Exercise; flipped: boolean; onFlip: () => void }) {
  const { t } = useI18n();
  return (
    <button type="button" className={`flashcard ${flipped ? "flipped" : ""}`} onClick={onFlip} disabled={flipped} aria-live="polite">
      {flipped ? (
        <span className="back">
          <RichText text={exercise.back ?? ""} />
        </span>
      ) : (
        <span className="hint">{t.lesson.card.hint}</span>
      )}
    </button>
  );
}
