// Mirrors the JSON returned by the Go backend (internal/crontab and internal/ai).

export type Severity = "error" | "warning" | "info";

export interface Issue {
  code: string;
  severity: Severity;
  message: string;
  line?: number;
  jobId?: string;
}

export interface Job {
  id: string;
  line: number;
  raw: string;
  schedule: string;
  expression: string;
  user?: string;
  command: string;
  label?: string;
  reboot?: boolean;
  valid: boolean;
  error?: string;
  description: string;
  nextRuns: string[];
  runsInWindow: number;
  runsPerDay: number;
  issues: Issue[];
}

export interface Overlap {
  jobIds: [string, string];
  count: number;
  first: string;
  sampleTimes: string[];
  severity: Severity;
}

export interface Peak {
  time: string;
  jobIds: string[];
}

export interface HeatmapCell {
  day: number; // 0 = Monday
  hour: number;
  count: number;
  regularCount: number; // without frequent jobs
  jobIds: string[];
}

export interface Report {
  jobs: Job[];
  env: { name: string; value: string; line: number }[];
  issues: Issue[];
  overlaps: Overlap[];
  peaks: Peak[];
  heatmap: { cells: HeatmapCell[]; max: number; regularMax: number; frequentJobIds: string[] };
  window: {
    from: string;
    to: string;
    days: number;
    serverTimezone: string;
    displayTimezone: string;
  };
  summary: {
    jobs: number;
    invalidJobs: number;
    runsInWindow: number;
    overlapPairs: number;
    errors: number;
    warnings: number;
    infos: number;
    busiestMinute: number;
  };
}

export interface AnalyzeRequest {
  crontab: string;
  format: "user" | "system";
  serverTimezone: string;
  displayTimezone: string;
  windowDays?: number;
  nextRuns?: number;
}

export interface JobInsight {
  jobId: string;
  purpose: string;
  riskLevel: "low" | "medium" | "high";
  risks: string[];
  suggestions: string[];
}

export interface Explanation {
  summary: string;
  jobs: JobInsight[];
  recommendations: string[];
}

export interface ExplainResponse {
  explanation: Explanation;
  usage: { model: string; inputTokens: number; outputTokens: number };
}

export interface ServerConfig {
  version: string;
  aiEnabled: boolean;
  aiModel?: string;
  maxLines: number;
  maxWindowDays: number;
}
