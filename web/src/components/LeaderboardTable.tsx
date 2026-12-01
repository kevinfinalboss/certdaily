import type { Dictionary } from "@/i18n/dictionaries";

export type BoardRow = { rank: number; user: string; xp: number; me?: boolean; delta?: number };

export function LeaderboardTable({ rows, t, promotionAfter }: { rows: BoardRow[]; t: Dictionary; promotionAfter?: number }) {
  return (
    <div className="table-scroll">
      <table className="top">
        <thead>
          <tr>
            <th>{t.board.rank}</th>
            <th>{t.board.user}</th>
            <th className="num">xp</th>
            {rows.some((r) => r.delta !== undefined) && <th className="num">Δ</th>}
          </tr>
        </thead>
        <tbody>
          {rows.flatMap((r, i) => {
            const name = r.user || t.auth.anonymous;
            const cells = [
              <tr key={r.rank} className={r.me ? "me" : ""}>
                <td>{r.rank}</td>
                <td>{r.me ? `${name} (${t.board.you})` : name}</td>
                <td className="num">{r.xp}</td>
                {r.delta !== undefined && (
                  <td className="num">
                    {r.delta > 0 ? <span className="up">▲{r.delta}</span> : r.delta < 0 ? <span className="down">▼{-r.delta}</span> : "·"}
                  </td>
                )}
              </tr>,
            ];
            if (promotionAfter && i === promotionAfter - 1 && i < rows.length - 1) {
              cells.push(
                <tr key="cut" className="cut">
                  <td colSpan={4}>{t.board.promotion}</td>
                </tr>,
              );
            }
            return cells;
          })}
        </tbody>
      </table>
    </div>
  );
}
