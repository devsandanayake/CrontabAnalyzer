"use client";

import { useState } from "react";
import type { Job, Report } from "@/lib/types";
import { formatDateTime } from "@/lib/format";
import { Card, SeverityBadge, jobName } from "./ui";

export function OverlapsPanel({ report, onHighlight }: { report: Report; onHighlight: (ids: string[]) => void }) {
  const [showAll, setShowAll] = useState(false);
  const jobs = new Map<string, Job>(report.jobs.map((j) => [j.id, j]));
  const important = report.overlaps.filter((o) => o.severity === "warning");
  const expected = report.overlaps.length - important.length;
  const list = showAll ? report.overlaps : important;
  const tz = report.window.displayTimezone;

  return (
    <Card title="Jobs that start at the same minute">
      {report.overlaps.length === 0 ? (
        <p className="text-sm text-muted">No two jobs start in the same minute in the next {report.window.days} days.</p>
      ) : (
        <>
          {important.length === 0 && !showAll && (
            <p className="text-sm text-muted">No overlaps between infrequent jobs.</p>
          )}
          <ul className="divide-y divide-border">
            {list.map((o) => (
              <li
                key={o.jobIds.join()}
                className="flex items-start gap-3 py-2.5 text-sm"
                onMouseEnter={() => onHighlight(o.jobIds)}
                onMouseLeave={() => onHighlight([])}
              >
                <SeverityBadge severity={o.severity} compact />
                <div className="min-w-0 flex-1">
                  <div className="truncate">
                    <span className="font-medium">{jobName(jobs.get(o.jobIds[0])!)}</span>
                    <span className="text-muted"> and </span>
                    <span className="font-medium">{jobName(jobs.get(o.jobIds[1])!)}</span>
                  </div>
                  <div className="text-xs text-muted">
                    {o.count}× in {report.window.days} days · first {formatDateTime(o.first, tz)}
                  </div>
                </div>
              </li>
            ))}
          </ul>
          {expected > 0 && (
            <button className="mt-2 text-xs text-muted underline" onClick={() => setShowAll(!showAll)}>
              {showAll ? "Hide" : "Show"} {expected} overlap{expected > 1 ? "s" : ""} with frequent jobs (expected)
            </button>
          )}
          {report.peaks[0] && report.peaks[0].jobIds.length > 2 && (
            <p className="mt-3 rounded-md bg-background p-2 text-xs">
              Busiest minute: <strong>{report.peaks[0].jobIds.length} jobs</strong> start at{" "}
              {formatDateTime(report.peaks[0].time, tz)}. Consider spreading them a few minutes apart.
            </p>
          )}
        </>
      )}
    </Card>
  );
}

export function IssuesPanel({ report }: { report: Report }) {
  const [showTips, setShowTips] = useState(false);
  const problems = report.issues.filter((i) => i.severity !== "info");
  const tips = report.issues.filter((i) => i.severity === "info");
  const list = showTips ? [...problems, ...tips] : problems;

  return (
    <Card title="Findings">
      {problems.length === 0 && <p className="mb-2 text-sm text-muted">No errors or warnings.</p>}
      <ul className="space-y-2">
        {list.map((i, idx) => (
          <li key={`${i.code}-${i.line ?? idx}`} className="flex items-start gap-2 text-sm">
            <SeverityBadge severity={i.severity} compact />
            <span className="min-w-0">
              {i.line && <span className="mr-1 font-mono text-xs text-muted">L{i.line}</span>}
              {i.message}
            </span>
          </li>
        ))}
      </ul>
      {tips.length > 0 && (
        <button className="mt-3 text-xs text-muted underline" onClick={() => setShowTips(!showTips)}>
          {showTips ? "Hide" : "Show"} {tips.length} tip{tips.length > 1 ? "s" : ""}
        </button>
      )}
    </Card>
  );
}
