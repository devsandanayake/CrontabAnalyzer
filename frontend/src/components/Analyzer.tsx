"use client";

import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { ApiError, analyze, explain, getConfig } from "@/lib/api";
import { browserTimeZone } from "@/lib/format";
import { SAMPLE_CRONTAB } from "@/lib/sample";
import type { AnalyzeRequest, ExplainResponse, JobInsight, Report, ServerConfig } from "@/lib/types";
import { AIPanel } from "./AIPanel";
import { IssuesPanel, OverlapsPanel } from "./FindingsPanels";
import { Heatmap } from "./Heatmap";
import { InputPanel, type InputState } from "./InputPanel";
import { JobsTable } from "./JobsTable";
import { SummaryTiles } from "./SummaryTiles";

const DEBOUNCE_MS = 350;
const noSubscribe = () => () => {};

export function Analyzer() {
  // displayTimezone "" means "the viewer's own zone".
  const [input, setInput] = useState<InputState>({
    crontab: SAMPLE_CRONTAB,
    format: "user",
    serverTimezone: "UTC",
    displayTimezone: "",
  });
  const [config, setConfig] = useState<ServerConfig | null>(null);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [highlight, setHighlight] = useState<Set<string>>(new Set());

  // The AI answer, with the exact input it was given.
  const [ai, setAi] = useState<{ key: string; res: ExplainResponse } | null>(null);
  const [aiLoading, setAiLoading] = useState(false);
  const [aiError, setAiError] = useState<string | null>(null);

  // UTC on the server render, the browser's zone once hydrated.
  const viewerTz = useSyncExternalStore(noSubscribe, browserTimeZone, () => "UTC");
  const request = useMemo<AnalyzeRequest>(
    () => ({ ...input, displayTimezone: input.displayTimezone || viewerTz }),
    [input, viewerTz],
  );
  const hasText = input.crontab.trim() !== "";

  useEffect(() => {
    const ctrl = new AbortController();
    getConfig(ctrl.signal).then(setConfig).catch(() => {});
    return () => ctrl.abort();
  }, []);

  // Re-analyze shortly after the user stops typing.
  useEffect(() => {
    if (!request.crontab.trim()) return;
    const ctrl = new AbortController();
    const timer = setTimeout(async () => {
      setLoading(true);
      try {
        setReport(await analyze(request, ctrl.signal));
        setError(null);
      } catch (e) {
        if (!ctrl.signal.aborted) setError(e instanceof Error ? e.message : String(e));
      } finally {
        if (!ctrl.signal.aborted) setLoading(false);
      }
    }, DEBOUNCE_MS);
    return () => {
      clearTimeout(timer);
      ctrl.abort();
    };
  }, [request]);

  const shownReport = hasText ? report : null;
  const shownError = hasText ? error : null;

  // An AI answer is only valid for the exact text it was given.
  const aiResult = ai && ai.key === input.crontab + input.format ? ai.res : null;

  const insights = useMemo(
    () => new Map<string, JobInsight>((aiResult?.explanation.jobs ?? []).map((j) => [j.jobId, j])),
    [aiResult],
  );

  async function runAI() {
    setAiLoading(true);
    setAiError(null);
    const key = input.crontab + input.format;
    try {
      setAi({ key, res: await explain(request) });
    } catch (e) {
      setAiError(e instanceof ApiError || e instanceof Error ? e.message : String(e));
    } finally {
      setAiLoading(false);
    }
  }

  return (
    <div className="mx-auto w-full max-w-7xl px-4 py-8 sm:px-6">
      <header className="mb-6">
        <h1 className="text-2xl font-semibold tracking-tight">Crontab Analyzer</h1>
        <p className="mt-1 text-sm text-muted">
          Paste a crontab to see when every job runs, which jobs collide, where the load piles up, and what could go wrong.
        </p>
      </header>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
        <div className="space-y-4">
          <InputPanel value={{ ...input, displayTimezone: request.displayTimezone }} onChange={setInput} loading={loading} />
          <AIPanel
            enabled={!!config?.aiEnabled}
            model={config?.aiModel}
            loading={aiLoading}
            error={aiError}
            result={aiResult}
            onRun={runAI}
            canRun={!!shownReport && shownReport.jobs.length > 0}
          />
        </div>

        <div className="space-y-4">
          {shownError && (
            <div className="rounded-xl border p-4 text-sm" style={{ borderColor: "var(--status-critical)" }}>
              {shownError}
            </div>
          )}
          {!shownReport && !shownError && (
            <div className="rounded-xl border border-dashed border-border p-10 text-center text-sm text-muted">
              Paste a crontab on the left to see the analysis.
            </div>
          )}
          {shownReport && (
            <>
              <SummaryTiles report={shownReport} />
              <Heatmap report={shownReport} onHighlight={(ids) => setHighlight(new Set(ids))} />
              <div className="grid gap-4 xl:grid-cols-2">
                <OverlapsPanel report={shownReport} onHighlight={(ids) => setHighlight(new Set(ids))} />
                <IssuesPanel report={shownReport} />
              </div>
            </>
          )}
        </div>
      </div>

      {shownReport && (
        <div className="mt-4">
          <JobsTable report={shownReport} highlight={highlight} insights={insights} />
        </div>
      )}

      <footer className="mt-10 text-center text-xs text-muted">
        Open source · {config ? `server ${config.version}` : "connecting to server…"}
      </footer>
    </div>
  );
}
