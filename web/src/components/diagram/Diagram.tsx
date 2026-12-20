"use client";

import { useEffect, useId, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { useI18n } from "@/i18n/I18nProvider";
import { icons, mediaURL, parseDiagram, type Diagram as Spec, type DiagramNode, type Glyph as GlyphSpec, type NodeState } from "./spec";

const CELL_W = 176;
const CELL_H = 132;
const NODE_W = 140;
const NODE_H = 84;
const GROUP_PAD = 16;
const GROUP_LABEL = 26;

const REDUCED = "(prefers-reduced-motion: reduce)";
function subscribeMotion(onChange: () => void) {
  const mq = window.matchMedia(REDUCED);
  mq.addEventListener("change", onChange);
  return () => mq.removeEventListener("change", onChange);
}
/** True when the viewer asked for less motion. The server assumes it, so nothing moves before hydration. */
function useReducedMotion() {
  return useSyncExternalStore(subscribeMotion, () => window.matchMedia(REDUCED).matches, () => true);
}

/** Plays only while the diagram is on screen. */
function useVisible(ref: React.RefObject<Element | null>) {
  const [visible, setVisible] = useState(false);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const io = new IntersectionObserver(([entry]) => setVisible(entry.isIntersecting), { threshold: 0.3 });
    io.observe(el);
    return () => io.disconnect();
  }, [ref]);
  return visible;
}

/** A built-in icon, drawn in the theme's color, or a media image shown as it is, such as a product icon. */
function Glyph({ glyph, x, y, size = 24 }: { glyph: GlyphSpec; x: number; y: number; size?: number }) {
  if (glyph.image) return <image href={mediaURL(glyph.image)} x={x} y={y} width={size} height={size} className="dg-image" />;
  if (!glyph.icon) return null;
  return (
    <g transform={`translate(${x} ${y}) scale(${size / 24})`} className="dg-icon">
      {icons[glyph.icon].map((d, i) => (
        <path key={i} d={d} />
      ))}
    </g>
  );
}

const center = (n: DiagramNode) => ({ x: n.at[0] * CELL_W + CELL_W / 2, y: n.at[1] * CELL_H + CELL_H / 2 });

/** Where the segment between two node centers leaves each node box. */
function clip(a: { x: number; y: number }, b: { x: number; y: number }) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const hw = NODE_W / 2 + 6;
  const hh = NODE_H / 2 + 6;
  const t = Math.min(dx === 0 ? Infinity : hw / Math.abs(dx), dy === 0 ? Infinity : hh / Math.abs(dy));
  return { x1: a.x + dx * t, y1: a.y + dy * t, x2: b.x - dx * t, y2: b.y - dy * t };
}

function layout(spec: Spec) {
  const byId = new Map(spec.nodes.map((n) => [n.id, n]));
  const groups = spec.groups.map((g) => {
    const cs = g.nodes.map((id) => center(byId.get(id)!));
    const x = Math.min(...cs.map((c) => c.x)) - NODE_W / 2 - GROUP_PAD;
    const y = Math.min(...cs.map((c) => c.y)) - NODE_H / 2 - GROUP_PAD - GROUP_LABEL;
    const w = Math.max(...cs.map((c) => c.x)) + NODE_W / 2 + GROUP_PAD - x;
    const h = Math.max(...cs.map((c) => c.y)) + NODE_H / 2 + GROUP_PAD - y;
    return { ...g, x, y, w, h };
  });
  const xs = [...spec.nodes.map((n) => center(n).x - NODE_W / 2), ...groups.map((g) => g.x)];
  const ys = [...spec.nodes.map((n) => center(n).y - NODE_H / 2), ...groups.map((g) => g.y)];
  const xe = [...spec.nodes.map((n) => center(n).x + NODE_W / 2), ...groups.map((g) => g.x + g.w)];
  const ye = [...spec.nodes.map((n) => center(n).y + NODE_H / 2), ...groups.map((g) => g.y + g.h)];
  const m = 10;
  const box = { x: Math.min(...xs) - m, y: Math.min(...ys) - m, w: Math.max(...xe) - Math.min(...xs) + 2 * m, h: Math.max(...ye) - Math.min(...ys) + 2 * m };
  return { byId, groups, box };
}

function DiagramView({ spec }: { spec: Spec }) {
  const { t } = useI18n();
  const uid = useId().replace(/[^a-zA-Z0-9_-]/g, "");
  const ref = useRef<HTMLElement>(null);
  const reduced = useReducedMotion();
  const visible = useVisible(ref);
  const [step, setStep] = useState(0);
  const [userPlaying, setUserPlaying] = useState<boolean | null>(null);
  const { byId, groups, box } = useMemo(() => layout(spec), [spec]);

  const steps = spec.steps;
  const playing = steps.length > 1 && (userPlaying ?? !reduced);
  useEffect(() => {
    if (!playing || !visible) return;
    const id = setTimeout(() => setStep((s) => (s + 1) % steps.length), spec.interval);
    return () => clearTimeout(id);
  }, [playing, visible, step, steps.length, spec.interval]);

  const current = steps[step];
  const hidden = new Set(current?.hide ?? []);
  const stateOf = (n: DiagramNode): NodeState | undefined => current?.states?.[n.id] ?? n.state;
  const flowing = (id: string, own?: boolean) => (current?.flows ? current.flows.includes(id) : !!own);
  const go = (to: number) => {
    setUserPlaying(false);
    setStep((to + steps.length) % steps.length);
  };
  const label = [spec.title, current?.caption ?? spec.caption].filter(Boolean).join(": ");

  return (
    <figure className="dg" ref={ref}>
      {spec.title && <div className="dg-title mono">{spec.title}</div>}
      <div className="dg-canvas">
        <svg viewBox={`${box.x} ${box.y} ${box.w} ${box.h}`} style={{ maxWidth: box.w }} role="img" aria-label={label}>
          <defs>
            <marker id={`${uid}-arrow`} viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
              <path d="M0 0L10 5L0 10z" className="dg-arrowhead" />
            </marker>
          </defs>

          {groups.map((g, i) => (
            <g key={g.id ?? i} className="dg-group" style={{ opacity: g.id && hidden.has(g.id) ? 0 : 1 }}>
              <rect x={g.x} y={g.y} width={g.w} height={g.h} rx={16} />
              <Glyph glyph={g} x={g.x + 12} y={g.y + 7} size={14} />
              <text x={g.x + (g.icon || g.image ? 32 : 14)} y={g.y + 18} className="dg-group-label">
                {g.label}
              </text>
            </g>
          ))}

          {spec.edges.map((e) => {
            const a = byId.get(e.from)!;
            const b = byId.get(e.to)!;
            const { x1, y1, x2, y2 } = clip(center(a), center(b));
            const gone = hidden.has(e.id) || hidden.has(e.from) || hidden.has(e.to);
            const moving = !gone && !reduced && flowing(e.id, e.flow);
            const path = `M${x1},${y1} L${x2},${y2}`;
            return (
              <g key={e.id} className={`dg-edge ${moving ? "flow" : ""}`} style={{ opacity: gone ? 0 : 1 }}>
                <path
                  d={path}
                  strokeDasharray={e.dashed ? "6 6" : undefined}
                  markerEnd={`url(#${uid}-arrow)`}
                  markerStart={e.both ? `url(#${uid}-arrow)` : undefined}
                />
                {moving &&
                  [0, 1, 2].map((k) => (
                    <circle key={k} r={3.5} className="dg-dot">
                      <animateMotion dur="1.8s" begin={`${k * 0.6}s`} repeatCount="indefinite" path={path} />
                    </circle>
                  ))}
                {e.label && (
                  <g transform={`translate(${(x1 + x2) / 2} ${(y1 + y2) / 2})`}>
                    <rect x={-(e.label.length * 3.9 + 8)} y={-11} width={e.label.length * 7.8 + 16} height={22} rx={6} className="dg-edge-label-bg" />
                    <text textAnchor="middle" y={4} className="dg-edge-label">
                      {e.label}
                    </text>
                  </g>
                )}
              </g>
            );
          })}

          {spec.nodes.map((n) => {
            const c = center(n);
            const st = stateOf(n);
            return (
              <g key={n.id} className={`dg-node ${st ?? ""}`} style={{ opacity: hidden.has(n.id) ? 0 : 1 }}>
                <g transform={`translate(${c.x - NODE_W / 2} ${c.y - NODE_H / 2})`}>
                  <rect width={NODE_W} height={NODE_H} rx={14} />
                  <Glyph glyph={n} x={NODE_W / 2 - 12} y={12} />
                  <text x={NODE_W / 2} y={n.note ? 54 : 60} textAnchor="middle" className="dg-label">
                    {n.label}
                  </text>
                  {n.note && (
                    <text x={NODE_W / 2} y={71} textAnchor="middle" className="dg-note">
                      {n.note}
                    </text>
                  )}
                  {st && st !== "dim" && <circle cx={NODE_W - 14} cy={14} r={5} className="dg-state" />}
                </g>
              </g>
            );
          })}
        </svg>
      </div>

      {steps.length > 0 ? (
        <figcaption className="dg-steps">
          <div className="dg-controls">
            <button type="button" className="icon-btn" onClick={() => go(step - 1)} aria-label={t.man.diagram.prev}>
              ‹
            </button>
            <button
              type="button"
              className="icon-btn"
              onClick={() => setUserPlaying(!playing)}
              aria-label={playing ? t.man.diagram.pause : t.man.diagram.play}
              disabled={steps.length < 2}
            >
              {playing ? "❚❚" : "▶"}
            </button>
            <button type="button" className="icon-btn" onClick={() => go(step + 1)} aria-label={t.man.diagram.next}>
              ›
            </button>
            <span className="dg-dots" aria-hidden="true">
              {steps.map((_, i) => (
                <i key={i} className={i === step ? "on" : ""} />
              ))}
            </span>
            <span className="mono dg-count">{t.man.diagram.step(step + 1, steps.length)}</span>
          </div>
          <p aria-live="polite">{current?.caption}</p>
        </figcaption>
      ) : (
        spec.caption && <figcaption className="dg-caption">{spec.caption}</figcaption>
      )}
    </figure>
  );
}

/** Renders a ```diagram block written in YAML: nodes with icons on a grid, groups, edges and optional animated steps. */
export function Diagram({ source }: { source: string }) {
  const parsed = useMemo(() => parseDiagram(source), [source]);
  if ("error" in parsed) {
    return (
      <div className="dg-error" role="alert">
        <b>diagram</b> {parsed.error}
      </div>
    );
  }
  return <DiagramView spec={parsed.diagram} />;
}
