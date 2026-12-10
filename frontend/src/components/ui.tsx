import type { ReactNode } from "react";
import type { Job, Severity } from "@/lib/types";

export function Card({ title, action, children, className = "" }: {
  title?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={`rounded-xl border border-border bg-surface p-5 ${className}`}>
      {(title || action) && (
        <header className="mb-4 flex items-center justify-between gap-3">
          {title && <h2 className="text-sm font-semibold">{title}</h2>}
          {action}
        </header>
      )}
      {children}
    </section>
  );
}

const SEVERITY: Record<Severity, { label: string; color: string; icon: ReactNode }> = {
  error: {
    label: "Error",
    color: "var(--status-critical)",
    icon: <path d="M8 1.5a6.5 6.5 0 1 1 0 13 6.5 6.5 0 0 1 0-13Zm-.75 3v4.5h1.5V4.5h-1.5Zm0 6v1.5h1.5V10.5h-1.5Z" />,
  },
  warning: {
    label: "Warning",
    color: "var(--status-warning)",
    icon: <path d="M8 1.2 15.3 14H.7L8 1.2Zm-.75 4.8v4h1.5V6h-1.5Zm0 5v1.5h1.5V11h-1.5Z" />,
  },
  info: {
    label: "Info",
    color: "var(--status-info)",
    icon: <path d="M8 1.5a6.5 6.5 0 1 1 0 13 6.5 6.5 0 0 1 0-13ZM7.25 7v4.5h1.5V7h-1.5Zm0-2.5V6h1.5V4.5h-1.5Z" />,
  },
};

/** Severity is shown as icon + label, never color alone. */
export function SeverityBadge({ severity, compact = false }: { severity: Severity; compact?: boolean }) {
  const s = SEVERITY[severity];
  return (
    <span className="inline-flex shrink-0 items-center gap-1 text-xs font-medium">
      <svg viewBox="0 0 16 16" className="size-3.5" fill={s.color} aria-hidden>
        {s.icon}
      </svg>
      <span className={compact ? "sr-only" : ""}>{s.label}</span>
    </span>
  );
}

export function jobName(job: Pick<Job, "label" | "command">): string {
  if (job.label) return job.label;
  const cmd = job.command || "(no command)";
  return cmd.length > 48 ? cmd.slice(0, 47) + "…" : cmd;
}

export function Spinner() {
  return (
    <span
      className="inline-block size-4 animate-spin rounded-full border-2 border-current border-t-transparent"
      aria-label="Loading"
    />
  );
}
