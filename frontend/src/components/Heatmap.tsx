"use client";

import { useMemo, useState } from "react";
import type { HeatmapCell, Job, Report } from "@/lib/types";
import { DAYS, hourLabel } from "@/lib/format";
import { Card, jobName } from "./ui";

const STEPS = 6;

function stepFor(count: number, max: number): number {
  if (count === 0 || max === 0) return 0;
  // Square-root scale so a few busy hours don't wash out the rest.
  return Math.max(1, Math.ceil(Math.sqrt(count / max) * STEPS));
}

export function Heatmap({ report, onHighlight }: {
  report: Report;
  onHighlight: (jobIds: string[]) => void;
}) {
  const [hover, setHover] = useState<{ cell: HeatmapCell; x: number; y: number } | null>(null);
  const [includeFrequent, setIncludeFrequent] = useState(false);
  const frequent = useMemo(() => new Set(report.heatmap.frequentJobIds), [report.heatmap.frequentJobIds]);
  const countOf = (c: HeatmapCell | null) => (c ? (includeFrequent ? c.count : c.regularCount) : 0);
  const idsOf = (c: HeatmapCell) => (includeFrequent ? c.jobIds : c.jobIds.filter((id) => !frequent.has(id)));
  const jobsById = useMemo(() => new Map<string, Job>(report.jobs.map((j) => [j.id, j])), [report.jobs]);

  const grid = useMemo(() => {
    const g: (HeatmapCell | null)[][] = Array.from({ length: 7 }, () => Array(24).fill(null));
    for (const c of report.heatmap.cells) g[c.day][c.hour] = c;
    return g;
  }, [report.heatmap.cells]);

  const max = includeFrequent ? report.heatmap.max : report.heatmap.regularMax;

  return (
    <Card
      title={`Job starts per hour over ${report.window.days} days (${report.window.displayTimezone})`}
      action={<Legend max={max} />}
    >
      {frequent.size > 0 && (
        <label className="mb-3 flex items-center gap-2 text-xs text-muted">
          <input type="checkbox" checked={includeFrequent} onChange={(e) => setIncludeFrequent(e.target.checked)} />
          Include {frequent.size} job{frequent.size > 1 ? "s" : ""} that run{frequent.size > 1 ? "" : "s"} more than twice an hour
          (they add the same load to every hour)
        </label>
      )}
      <div className="relative overflow-x-auto" onMouseLeave={() => { setHover(null); onHighlight([]); }}>
        <table className="w-full border-separate" style={{ borderSpacing: 2 }}>
          <caption className="sr-only">
            Number of job starts for each weekday and hour. Hover a cell to see which jobs run then.
          </caption>
          <thead>
            <tr>
              <th />
              {Array.from({ length: 24 }, (_, h) => (
                <th key={h} scope="col" className="pb-1 text-center text-[10px] font-normal text-muted tabular-nums">
                  {h % 3 === 0 ? hourLabel(h) : ""}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {grid.map((row, d) => (
              <tr key={d}>
                <th scope="row" className="pr-2 text-left text-xs font-normal text-muted">{DAYS[d]}</th>
                {row.map((cell, h) => {
                  const count = countOf(cell);
                  return (
                    <td
                      key={h}
                      aria-label={`${DAYS[d]} ${hourLabel(h)}:00, ${count} job starts`}
                      className="h-7 min-w-5 rounded-[3px] p-0 outline-offset-1 hover:outline-2 hover:outline-foreground"
                      style={{ background: `var(--heat-${stepFor(count, max)})` }}
                      onMouseEnter={(e) => {
                        const box = e.currentTarget.getBoundingClientRect();
                        const parent = e.currentTarget.closest("div")!.getBoundingClientRect();
                        const shown = count > 0 && cell ? cell : null;
                        setHover(shown ? { cell: shown, x: box.left - parent.left + box.width / 2, y: box.top - parent.top } : null);
                        onHighlight(shown ? idsOf(shown) : []);
                      }}
                    />
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>

        {hover && (
          <div
            className="pointer-events-none absolute z-10 w-64 -translate-x-1/2 -translate-y-full rounded-lg border border-border bg-surface p-3 text-xs shadow-lg"
            style={{ left: hover.x, top: hover.y - 6 }}
          >
            <div className="font-semibold">
              {DAYS[hover.cell.day]} {hourLabel(hover.cell.hour)}:00–{hourLabel(hover.cell.hour)}:59
            </div>
            <div className="mb-1.5 text-muted">{countOf(hover.cell)} job start{countOf(hover.cell) === 1 ? "" : "s"}</div>
            <ul className="space-y-0.5">
              {idsOf(hover.cell).slice(0, 6).map((id) => (
                <li key={id} className="truncate">{jobsById.get(id) ? jobName(jobsById.get(id)!) : id}</li>
              ))}
              {idsOf(hover.cell).length > 6 && <li className="text-muted">+{idsOf(hover.cell).length - 6} more</li>}
            </ul>
          </div>
        )}
      </div>
    </Card>
  );
}

function Legend({ max }: { max: number }) {
  return (
    <div className="flex items-center gap-1.5 text-[11px] text-muted">
      <span>0</span>
      {Array.from({ length: STEPS + 1 }, (_, i) => (
        <span key={i} className="size-3 rounded-[2px]" style={{ background: `var(--heat-${i})` }} />
      ))}
      <span className="tabular-nums">{max}</span>
    </div>
  );
}
