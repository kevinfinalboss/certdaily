"use client";

import type { Exercise } from "@/lib/api";
import { useI18n } from "@/i18n/I18nProvider";
import { RichText } from "@/components/RichText";

export type Verdict = "ok" | "bad" | null;

/**
 * What the learner picked so far. choice: choice, fill, select and bug; built:
 * build tokens, or the picked options (multi) or items in order (order);
 * pairs: the option of each item (match); yes: the answer to each statement (yesno).
 */
export type Selection = { choice: number | null; built: number[]; text: string; pairs: (number | null)[]; yes: (boolean | null)[] };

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

/** Pick every right option: "choose two". */
export function MultiExercise({
  exercise,
  selection,
  verdict,
  order,
  onToggle,
}: Omit<Props, "onChoose"> & { order?: number[]; onToggle: (i: number) => void }) {
  const { t } = useI18n();
  const options = exercise.options ?? [];
  return (
    <>
      <p className="choose-n">{t.lesson.exam.chooseN(exercise.choose ?? 0)}</p>
      <div className="options">
        {displayOrder(options.length, order).map((i, pos) => {
          const picked = selection.built.includes(i);
          return (
            <button key={i} className={`opt multi ${picked ? (verdict ?? "sel") : ""}`} onClick={() => onToggle(i)} aria-pressed={picked}>
              <span className="key">{picked ? "✓" : pos + 1}</span>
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

/** Answer yes or no to each statement. */
export function YesNoExercise({
  exercise,
  selection,
  verdict,
  onAnswer,
}: Omit<Props, "onChoose"> & { onAnswer: (row: number, yes: boolean) => void }) {
  const { t } = useI18n();
  return (
    <div className={`yesno ${verdict ?? ""}`}>
      <div className="yesno-head">
        <span />
        <span>{t.lesson.exam.yes}</span>
        <span>{t.lesson.exam.no}</span>
      </div>
      {(exercise.statements ?? []).map((st, row) => (
        <div key={row} className="yesno-row">
          <span className="label">
            <RichText text={st} />
          </span>
          {[true, false].map((v) => (
            <button
              key={String(v)}
              className={`yn ${selection.yes[row] === v ? "on" : ""}`}
              onClick={() => onAnswer(row, v)}
              aria-pressed={selection.yes[row] === v}
              aria-label={`${st}: ${v ? t.lesson.exam.yes : t.lesson.exam.no}`}
            >
              {selection.yes[row] === v ? "●" : "○"}
            </button>
          ))}
        </div>
      ))}
    </div>
  );
}

/**
 * Match each item to an option, as the exam's drag and drop. Tap an item and
 * then an option, or drag the option onto the item. An option can be used for
 * several items, and some may be left over.
 */
export function MatchExercise({
  exercise,
  selection,
  verdict,
  order,
  active,
  onActivate,
  onPlace,
  onClear,
}: Omit<Props, "onChoose"> & {
  order?: number[];
  active: number;
  onActivate: (row: number) => void;
  onPlace: (row: number, option: number) => void;
  onClear: (row: number) => void;
}) {
  const { t } = useI18n();
  const options = exercise.options ?? [];
  return (
    <div className={`match ${verdict ?? ""}`}>
      <p className="choose-n">{t.lesson.exam.matchHint}</p>
      <div className="match-bank">
        {displayOrder(options.length, order).map((i) => (
          <button
            key={i}
            className="chip"
            draggable={verdict === null}
            onDragStart={(e) => e.dataTransfer.setData("text/plain", String(i))}
            onClick={() => onPlace(active, i)}
          >
            <RichText text={options[i]} />
          </button>
        ))}
      </div>
      <div className="match-rows">
        {(exercise.items ?? []).map((item, row) => {
          const placed = selection.pairs[row];
          return (
            <div
              key={row}
              className={`match-row ${row === active && verdict === null ? "active" : ""}`}
              onClick={() => onActivate(row)}
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => {
                e.preventDefault();
                const i = Number.parseInt(e.dataTransfer.getData("text/plain"), 10);
                if (!Number.isNaN(i)) onPlace(row, i);
              }}
            >
              <span className="label">
                <RichText text={item} />
              </span>
              <button
                className={`slot ${placed !== null && placed !== undefined ? "filled" : "empty"}`}
                onClick={(e) => {
                  e.stopPropagation();
                  if (placed !== null && placed !== undefined) onClear(row);
                  else onActivate(row);
                }}
                aria-label={placed !== null && placed !== undefined ? t.lesson.remove(options[placed]) : t.lesson.emptySlot}
              >
                {placed !== null && placed !== undefined ? <RichText text={options[placed]} /> : t.lesson.exam.drop}
              </button>
            </div>
          );
        })}
      </div>
    </div>
  );
}

/** Put the items in order: tap them in sequence, tap a placed one to take it back. */
export function OrderExercise({
  exercise,
  selection,
  verdict,
  order,
  onAdd,
  onRemove,
}: Omit<Props, "onChoose"> & { order?: number[]; onAdd: (i: number) => void; onRemove: (pos: number) => void }) {
  const { t } = useI18n();
  const items = exercise.items ?? [];
  return (
    <div className={`order ${verdict ?? ""}`}>
      <p className="choose-n">{t.lesson.exam.orderHint}</p>
      <ol className="order-list">
        {selection.built.map((i, pos) => (
          <li key={i}>
            <button className="chip placed" onClick={() => onRemove(pos)}>
              <span className="n">{pos + 1}</span>
              <RichText text={items[i]} />
            </button>
          </li>
        ))}
        {selection.built.length < items.length && <li className="order-next">{selection.built.length + 1}</li>}
      </ol>
      <div className="match-bank">
        {displayOrder(items.length, order).map((i) =>
          selection.built.includes(i) ? null : (
            <button key={i} className="chip" onClick={() => onAdd(i)}>
              <RichText text={items[i]} />
            </button>
          ),
        )}
      </div>
    </div>
  );
}

/** Complete the sentence: the exam's "hot area" drop-down, shown as prose. */
export function SelectExercise({
  exercise,
  selection,
  verdict,
  order,
  onChoose,
  onClear,
}: Props & { order?: number[]; onClear: () => void }) {
  const { t } = useI18n();
  const picked = selection.choice;
  const options = exercise.options ?? [];
  return (
    <div className="select-ex">
      <p className="sentence">
        {exercise.before}{" "}
        <button className={`slot ${verdict ?? (picked !== null ? "filled" : "empty")}`} onClick={onClear} aria-label={t.lesson.emptySlot}>
          {picked !== null ? options[picked] : "▾"}
        </button>{" "}
        {exercise.after}
      </p>
      <div className="options">
        {displayOrder(options.length, order).map((i, pos) => (
          <button key={i} className={`opt ${picked === i ? (verdict ?? "sel") : ""}`} onClick={() => onChoose(i)}>
            <span className="key">{pos + 1}</span>
            <span className="label">
              <RichText text={options[i]} />
            </span>
          </button>
        ))}
      </div>
    </div>
  );
}
