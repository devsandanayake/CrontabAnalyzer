"use client";

import { Fragment, useState } from "react";
import type { JobInsight, Report } from "@/lib/types";
import { formatDateTime, formatRunsPerDay } from "@/lib/format";
import { Card, SeverityBadge, jobName } from "./ui";
import { RiskBadge } from "./AIPanel";

export function JobsTable({ report, highlight, insights }: {
  report: Report;
  highlight: Set<string>;
  insights: Map<string, JobInsight>;
}) {
  const [open, setOpen] = useState<string | null>(null);
  const tz = report.window.displayTimezone;

  return (
    <Card title={`Jobs (${report.jobs.length})`}>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-border text-left text-xs text-muted">
              <th className="py-2 pr-3 font-normal">Line</th>
              <th className="py-2 pr-3 font-normal">Job</th>
              <th className="py-2 pr-3 font-normal">Schedule</th>
              <th className="py-2 pr-3 font-normal">Next run</th>
              <th className="py-2 pr-3 text-right font-normal">Frequency</th>
              <th className="py-2 font-normal">Findings</th>
            </tr>
          </thead>
          <tbody>
            {report.jobs.map((job) => {
              const isOpen = open === job.id;
              const insight = insights.get(job.id);
              const problems = job.issues.filter((i) => i.severity !== "info");
              const tips = job.issues.length - problems.length;
              return (
                <Fragment key={job.id}>
                  <tr
                    onClick={() => setOpen(isOpen ? null : job.id)}
                    className={`cursor-pointer border-b border-border align-top transition-colors hover:bg-background ${highlight.has(job.id) ? "bg-[var(--heat-1)]/40" : ""}`}
                    aria-expanded={isOpen}
                  >
                    <td className="py-2.5 pr-3 font-mono text-xs text-muted">{job.line}</td>
                    <td className="max-w-72 py-2.5 pr-3">
                      <div className="truncate font-medium">{jobName(job)}</div>
                      {job.label && <div className="truncate font-mono text-xs text-muted">{job.command}</div>}
                    </td>
                    <td className="py-2.5 pr-3">
                      <code className="font-mono text-xs">{job.schedule || "—"}</code>
                      <div className="text-xs text-muted">{job.valid ? job.description : job.error}</div>
                    </td>
                    <td className="whitespace-nowrap py-2.5 pr-3 text-xs tabular-nums">
                      {job.nextRuns[0] ? formatDateTime(job.nextRuns[0], tz) : job.reboot ? "At startup" : "—"}
                    </td>
                    <td className="whitespace-nowrap py-2.5 pr-3 text-right text-xs tabular-nums">{formatRunsPerDay(job.runsPerDay)}</td>
                    <td className="py-2.5">
                      <div className="flex flex-wrap items-center gap-2">
                        {insight && <RiskBadge level={insight.riskLevel} />}
                        {problems.map((i) => <SeverityBadge key={i.code} severity={i.severity} compact />)}
                        {tips > 0 && <span className="text-xs text-muted">{tips} tip{tips > 1 ? "s" : ""}</span>}
                        {job.issues.length === 0 && !insight && <span className="text-xs text-muted">—</span>}
                      </div>
                    </td>
                  </tr>
                  {isOpen && (
                    <tr className="border-b border-border bg-background">
                      <td />
                      <td colSpan={5} className="py-3 pr-3">
                        <JobDetails jobId={job.id} report={report} insight={insight} />
                      </td>
                    </tr>
                  )}
                </Fragment>
              );
            })}
          </tbody>
        </table>
      </div>
      <p className="mt-3 text-xs text-muted">Click a job for its next runs and findings. Times are shown in {tz}.</p>
    </Card>
  );
}

function JobDetails({ jobId, report, insight }: { jobId: string; report: Report; insight?: JobInsight }) {
  const job = report.jobs.find((j) => j.id === jobId)!;
  const tz = report.window.displayTimezone;
  return (
    <div className="grid gap-4 text-xs md:grid-cols-2">
      <div>
        <div className="mb-1 font-semibold">Line {job.line}</div>
        <pre className="mb-3 overflow-x-auto whitespace-pre-wrap break-all rounded-md border border-border bg-surface p-2 font-mono">{job.raw.trim()}</pre>
        {job.nextRuns.length > 0 && (
          <>
            <div className="mb-1 font-semibold">Next {job.nextRuns.length} runs</div>
            <ol className="grid grid-cols-2 gap-x-4 gap-y-0.5 tabular-nums">
              {job.nextRuns.map((t) => <li key={t}>{formatDateTime(t, tz)}</li>)}
            </ol>
          </>
        )}
      </div>
      <div className="space-y-3">
        {job.issues.length > 0 && (
          <div>
            <div className="mb-1 font-semibold">Findings</div>
            <ul className="space-y-1.5">
              {job.issues.map((i) => (
                <li key={i.code} className="flex gap-2">
                  <SeverityBadge severity={i.severity} compact />
                  <span>{i.message}</span>
                </li>
              ))}
            </ul>
          </div>
        )}
        {insight && (
          <div>
            <div className="mb-1 flex items-center gap-2 font-semibold">AI review <RiskBadge level={insight.riskLevel} /></div>
            <p className="mb-1.5">{insight.purpose}</p>
            {insight.risks.length > 0 && (
              <ul className="mb-1.5 list-disc space-y-0.5 pl-4">{insight.risks.map((r) => <li key={r}>{r}</li>)}</ul>
            )}
            {insight.suggestions.length > 0 && (
              <ul className="list-disc space-y-0.5 pl-4 text-muted">{insight.suggestions.map((s) => <li key={s}>{s}</li>)}</ul>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
