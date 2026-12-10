import type { Report } from "@/lib/types";

export function SummaryTiles({ report }: { report: Report }) {
  const s = report.summary;
  const warningOverlaps = report.overlaps.filter((o) => o.severity === "warning").length;
  const tiles = [
    { label: "Jobs", value: s.jobs, note: s.invalidJobs ? `${s.invalidJobs} invalid` : "all valid" },
    { label: `Runs in ${report.window.days} days`, value: s.runsInWindow.toLocaleString(), note: `busiest minute: ${s.busiestMinute || 1} job${s.busiestMinute > 1 ? "s" : ""}` },
    { label: "Overlapping pairs", value: warningOverlaps, note: `${s.overlapPairs - warningOverlaps} with frequent jobs` },
    { label: "Problems", value: s.errors + s.warnings, note: `${s.errors} errors, ${s.warnings} warnings, ${s.infos} tips` },
  ];
  return (
    <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {tiles.map((t) => (
        <div key={t.label} className="rounded-xl border border-border bg-surface p-4">
          <div className="text-xs text-muted">{t.label}</div>
          <div className="mt-1 text-2xl font-semibold tabular-nums">{t.value}</div>
          <div className="mt-1 text-xs text-muted">{t.note}</div>
        </div>
      ))}
    </div>
  );
}
