import type { AnalyzeRequest, ExplainResponse, Report, ServerConfig } from "./types";

// Requests go to /api on this origin; next.config.ts proxies them to the Go backend.
const BASE = "/api/v1";

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public code: string,
  ) {
    super(message);
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(BASE + path, {
      ...init,
      headers: { "Content-Type": "application/json", ...init?.headers },
    });
  } catch {
    throw new ApiError("Cannot reach the analyzer backend. Is it running?", 0, "network");
  }
  const body = await res.json().catch(() => null);
  if (!res.ok) {
    const err = body?.error;
    throw new ApiError(err?.message ?? `Request failed (${res.status})`, res.status, err?.code ?? "unknown");
  }
  return body as T;
}

export function getConfig(signal?: AbortSignal) {
  return request<ServerConfig>("/config", { signal });
}

export function analyze(req: AnalyzeRequest, signal?: AbortSignal) {
  return request<Report>("/analyze", { method: "POST", body: JSON.stringify(req), signal });
}

export function explain(req: AnalyzeRequest, signal?: AbortSignal) {
  return request<ExplainResponse>("/explain", { method: "POST", body: JSON.stringify(req), signal });
}
