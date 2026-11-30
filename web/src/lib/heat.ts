export type HeatLevel = "" | "l1" | "l2" | "l3" | "inc" | "future";

export const HEAT_WEEKS = 14;

function iso(d: Date) {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

/** Levels for 14 weeks ending this week, Monday first, one column per week. */
export function buildHeat(xpByDay: Map<string, number>, today = new Date()): HeatLevel[] {
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate());
  start.setDate(start.getDate() - ((start.getDay() + 6) % 7) - (HEAT_WEEKS - 1) * 7);
  const todayKey = iso(today);
  const out: HeatLevel[] = [];
  for (let i = 0; i < HEAT_WEEKS * 7; i++) {
    const d = new Date(start);
    d.setDate(start.getDate() + i);
    const key = iso(d);
    if (key > todayKey) {
      out.push("future");
      continue;
    }
    const xp = xpByDay.get(key) ?? 0;
    out.push(xp <= 0 ? "" : xp < 30 ? "l1" : xp < 60 ? "l2" : "l3");
  }
  return out;
}

/** Deterministic sample used on the marketing page: a 12-day streak after one missed day. */
export function sampleHeat(): HeatLevel[] {
  let seed = 7;
  const rnd = () => (seed = (seed * 9301 + 49297) % 233280) / 233280;
  const total = HEAT_WEEKS * 7;
  const todayIndex = total - 3;
  return Array.from({ length: total }, (_, i): HeatLevel => {
    if (i > todayIndex) return "future";
    const daysAgo = todayIndex - i;
    if (daysAgo < 12) return rnd() > 0.5 ? "l3" : "l2";
    if (daysAgo === 12) return "inc";
    const r = rnd();
    return r < 0.18 ? "" : r < 0.45 ? "l1" : r < 0.8 ? "l2" : "l3";
  });
}
