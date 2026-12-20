import { parse } from "yaml";
import icons from "./icons.json";

export type IconName = keyof typeof icons;
export type NodeState = "ok" | "bad" | "pending" | "new" | "dim";

/** A node or group shows a built-in icon or an image from the manual's media, such as an Azure icon. */
export type Glyph = { icon?: IconName; image?: string };

export type DiagramNode = Glyph & {
  id: string;
  label: string;
  note?: string;
  /** Grid cell as [column, row]; halves like 1.5 place a node between cells. */
  at: [number, number];
  state?: NodeState;
};
export type DiagramEdge = { id: string; from: string; to: string; label?: string; flow?: boolean; dashed?: boolean; both?: boolean };
export type DiagramGroup = Glyph & { id?: string; label: string; nodes: string[] };
export type DiagramStep = {
  caption: string;
  /** Node, edge or group ids hidden in this step. */
  hide?: string[];
  states?: Record<string, NodeState>;
  /** Edge ids with moving packets in this step; defaults to the edges marked flow. */
  flows?: string[];
};
export type Diagram = {
  title?: string;
  caption?: string;
  nodes: DiagramNode[];
  edges: DiagramEdge[];
  groups: DiagramGroup[];
  steps: DiagramStep[];
  /** Milliseconds per step when playing. */
  interval: number;
};

const STATES: NodeState[] = ["ok", "bad", "pending", "new", "dim"];
const isIcon = (v: unknown): v is IconName => typeof v === "string" && v in icons;
const isStr = (v: unknown): v is string => typeof v === "string" && v.length > 0;
const IMAGE = /^[a-z0-9][a-z0-9_-]*(\/[a-z0-9][a-z0-9._-]*)*\.(svg|png|webp)$/;

/** Checks a node's or group's glyph. The Go content tests apply the same rule. */
function glyphError(g: { icon?: unknown; image?: unknown }, required: boolean): string | null {
  if (g.icon !== undefined && g.image !== undefined) return "use icon or image, not both";
  if (g.image !== undefined) return typeof g.image === "string" && IMAGE.test(g.image) && !g.image.includes("..") ? null : `bad image ${g.image}`;
  if (g.icon === undefined && !required) return null;
  return isIcon(g.icon) ? null : `unknown icon ${g.icon}`;
}

/** The URL of a media image, served by the API. */
export const mediaURL = (image: string) => `/api/v1/media/${image}`;

/** Parses the YAML of a ```diagram block. The Go content tests apply the same rules. */
export function parseDiagram(source: string): { diagram: Diagram } | { error: string } {
  let raw: Record<string, unknown>;
  try {
    raw = parse(source);
  } catch (e) {
    return { error: e instanceof Error ? e.message : String(e) };
  }
  if (!raw || typeof raw !== "object") return { error: "expected a mapping with nodes" };

  const errors: string[] = [];
  const nodes: DiagramNode[] = [];
  const ids = new Set<string>();
  for (const [i, n] of (Array.isArray(raw.nodes) ? raw.nodes : []).entries()) {
    const at = n?.at;
    if (!isStr(n?.id)) errors.push(`nodes[${i}]: id is required`);
    else if (ids.has(n.id)) errors.push(`nodes[${i}]: duplicate id ${n.id}`);
    const nodeGlyph = glyphError(n ?? {}, true);
    if (nodeGlyph) errors.push(`nodes[${i}]: ${nodeGlyph}`);
    if (!isStr(n?.label)) errors.push(`nodes[${i}]: label is required`);
    if (!Array.isArray(at) || at.length !== 2 || !at.every((v) => typeof v === "number" && v >= 0)) errors.push(`nodes[${i}]: at must be [column, row]`);
    if (n?.state !== undefined && !STATES.includes(n.state)) errors.push(`nodes[${i}]: unknown state ${n.state}`);
    if (isStr(n?.id)) ids.add(n.id);
    nodes.push(n as DiagramNode);
  }
  if (nodes.length === 0) errors.push("at least one node is required");

  const edges: DiagramEdge[] = [];
  for (const [i, e] of (Array.isArray(raw.edges) ? raw.edges : []).entries()) {
    if (!ids.has(e?.from)) errors.push(`edges[${i}]: unknown from ${e?.from}`);
    if (!ids.has(e?.to)) errors.push(`edges[${i}]: unknown to ${e?.to}`);
    edges.push({ ...e, id: isStr(e?.id) ? e.id : `${e?.from}->${e?.to}` });
  }

  const groups: DiagramGroup[] = [];
  for (const [i, g] of (Array.isArray(raw.groups) ? raw.groups : []).entries()) {
    if (!isStr(g?.label)) errors.push(`groups[${i}]: label is required`);
    const groupGlyph = glyphError(g ?? {}, false);
    if (groupGlyph) errors.push(`groups[${i}]: ${groupGlyph}`);
    const members = Array.isArray(g?.nodes) ? g.nodes : [];
    if (members.length === 0) errors.push(`groups[${i}]: nodes is required`);
    for (const m of members) if (!ids.has(m)) errors.push(`groups[${i}]: unknown node ${m}`);
    groups.push(g as DiagramGroup);
  }

  const known = new Set([...ids, ...edges.map((e) => e.id), ...groups.flatMap((g) => (g.id ? [g.id] : []))]);
  const steps: DiagramStep[] = [];
  for (const [i, s] of (Array.isArray(raw.steps) ? raw.steps : []).entries()) {
    if (!isStr(s?.caption)) errors.push(`steps[${i}]: caption is required`);
    for (const h of s?.hide ?? []) if (!known.has(h)) errors.push(`steps[${i}]: unknown id ${h} in hide`);
    for (const [id, st] of Object.entries(s?.states ?? {})) {
      if (!ids.has(id)) errors.push(`steps[${i}]: unknown node ${id} in states`);
      if (!STATES.includes(st as NodeState)) errors.push(`steps[${i}]: unknown state ${st}`);
    }
    for (const f of s?.flows ?? []) if (!edges.some((e) => e.id === f)) errors.push(`steps[${i}]: unknown edge ${f} in flows`);
    steps.push(s as DiagramStep);
  }

  if (errors.length > 0) return { error: errors.join("; ") };
  return {
    diagram: {
      title: isStr(raw.title) ? raw.title : undefined,
      caption: isStr(raw.caption) ? raw.caption : undefined,
      nodes,
      edges,
      groups,
      steps,
      interval: typeof raw.interval === "number" && raw.interval >= 800 ? raw.interval : 2600,
    },
  };
}

export { icons };
