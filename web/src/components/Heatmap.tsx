import type { HeatLevel } from "@/lib/heat";

export function Heatmap({ levels, label }: { levels: HeatLevel[]; label: string }) {
  return (
    <div className="heat" role="img" aria-label={label}>
      {levels.map((l, i) => (
        <i key={i} className={l} />
      ))}
    </div>
  );
}
