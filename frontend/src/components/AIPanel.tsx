"use client";

import type { ExplainResponse, JobInsight } from "@/lib/types";
import { Card, Spinner } from "./ui";

const RISK: Record<JobInsight["riskLevel"], { label: string; color: string }> = {
  high: { label: "High risk", color: "var(--status-critical)" },
  medium: { label: "Medium risk", color: "var(--status-warning)" },
  low: { label: "Low risk", color: "var(--status-good)" },
};

export function RiskBadge({ level }: { level: JobInsight["riskLevel"] }) {
  const r = RISK[level];
  return (
    <span className="inline-flex items-center gap-1 rounded-full border border-border px-1.5 py-0.5 text-[11px] font-medium">
      <span className="size-2 rounded-full" style={{ background: r.color }} aria-hidden />
      {r.label}
    </span>
  );
}

export function AIPanel({ enabled, model, loading, error, result, onRun, canRun }: {
  enabled: boolean;
  model?: string;
  loading: boolean;
  error: string | null;
  result: ExplainResponse | null;
  onRun: () => void;
  canRun: boolean;
}) {
  const action = enabled ? (
    <button
      onClick={onRun}
      disabled={loading || !canRun}
      className="inline-flex items-center gap-2 rounded-md bg-foreground px-3 py-1.5 text-xs font-medium text-background disabled:opacity-50"
    >
      {loading && <Spinner />}
      {loading ? "Thinking…" : result ? "Run again" : "Explain with AI"}
    </button>
  ) : null;

  return (
    <Card title="AI review" action={action}>
      {!enabled && (
        <p className="text-sm text-muted">
          AI is off on this server. Set <code className="font-mono">ANTHROPIC_API_KEY</code> for the backend to turn it on.
          Everything else works without it.
        </p>
      )}
      {enabled && !result && !loading && !error && (
        <p className="text-sm text-muted">
          Get a plain-English explanation of each job, its risks, and suggested fixes. Passwords and tokens are masked
          before the crontab is sent{model ? ` to ${model}` : ""}.
        </p>
      )}
      {loading && <p className="text-sm text-muted">Reviewing the crontab. This can take up to a minute.</p>}
      {error && <p className="text-sm" style={{ color: "var(--status-critical)" }}>{error}</p>}
      {result && !loading && (
        <div className="space-y-4 text-sm">
          <p>{result.explanation.summary}</p>
          {result.explanation.recommendations.length > 0 && (
            <div>
              <div className="mb-1 text-xs font-semibold">Recommendations</div>
              <ol className="list-decimal space-y-1 pl-5">
                {result.explanation.recommendations.map((r) => <li key={r}>{r}</li>)}
              </ol>
            </div>
          )}
          <p className="text-xs text-muted">
            Per-job notes are in the jobs table. AI can be wrong: check before you change production. ·{" "}
            {result.usage.model}, {result.usage.inputTokens + result.usage.outputTokens} tokens
          </p>
        </div>
      )}
    </Card>
  );
}
