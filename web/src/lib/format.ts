const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [
  ["day", 86_400_000],
  ["hour", 3_600_000],
  ["minute", 60_000],
];

/** "2 days ago", "há 3 horas" in the learner's language. */
export function timeAgo(iso: string, tag: string, now = Date.now()) {
  const diff = new Date(iso).getTime() - now;
  const fmt = new Intl.RelativeTimeFormat(tag, { numeric: "auto" });
  for (const [unit, ms] of UNITS) {
    if (Math.abs(diff) >= ms || unit === "minute") return fmt.format(Math.round(diff / ms), unit);
  }
  return "";
}

/** 09:14 for today, otherwise a short date. */
export function logTime(iso: string, tag: string, now = new Date()) {
  const d = new Date(iso);
  const sameDay = d.toDateString() === now.toDateString();
  return sameDay
    ? d.toLocaleTimeString(tag, { hour: "2-digit", minute: "2-digit", hourCycle: "h23" })
    : d.toLocaleDateString(tag, { day: "2-digit", month: "2-digit" });
}

export function formatNumber(n: number, tag: string) {
  return new Intl.NumberFormat(tag).format(n);
}
