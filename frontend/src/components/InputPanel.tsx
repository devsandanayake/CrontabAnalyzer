"use client";

import { useSyncExternalStore } from "react";
import { SERVER_ZONES, allTimeZones } from "@/lib/format";
import { SAMPLE_CRONTAB } from "@/lib/sample";
import { Card, Spinner } from "./ui";

const noSubscribe = () => () => {};

export interface InputState {
  crontab: string;
  format: "user" | "system";
  serverTimezone: string;
  displayTimezone: string;
}

export function InputPanel({ value, onChange, loading }: {
  value: InputState;
  onChange: (next: InputState) => void;
  loading: boolean;
}) {
  // The zone list differs between Node and browsers, so fill it in after hydration.
  const zones = useSyncExternalStore(noSubscribe, allTimeZones, () => SERVER_ZONES);
  const set = <K extends keyof InputState>(key: K, v: InputState[K]) => onChange({ ...value, [key]: v });

  return (
    <Card
      title={<span className="flex items-center gap-2">Crontab {loading && <Spinner />}</span>}
      action={
        <div className="flex gap-2 text-xs">
          <button className="rounded-md border border-border px-2 py-1 hover:bg-background" onClick={() => set("crontab", SAMPLE_CRONTAB)}>
            Load example
          </button>
          <button className="rounded-md border border-border px-2 py-1 hover:bg-background" onClick={() => set("crontab", "")}>
            Clear
          </button>
        </div>
      }
    >
      <label htmlFor="crontab" className="sr-only">Crontab</label>
      <textarea
        id="crontab"
        value={value.crontab}
        onChange={(e) => set("crontab", e.target.value)}
        spellCheck={false}
        placeholder={"Paste the output of crontab -l here\n\n0 2 * * * /usr/local/bin/backup.sh"}
        className="h-80 w-full resize-y rounded-lg border border-border bg-background p-3 font-mono text-[13px] leading-relaxed outline-none focus:border-foreground/40"
      />
      <p className="mt-2 text-xs text-muted">
        Analysis runs on the server you are connected to. Nothing is stored. Passwords and tokens are masked before anything is sent to AI.
      </p>

      <div className="mt-4 grid gap-3 sm:grid-cols-3">
        <Field label="Format">
          <select value={value.format} onChange={(e) => set("format", e.target.value as InputState["format"])} className={selectClass}>
            <option value="user">User (crontab -l)</option>
            <option value="system">System (/etc/crontab)</option>
          </select>
        </Field>
        <Field label="Server time zone">
          <ZoneSelect zones={zones} value={value.serverTimezone} onChange={(v) => set("serverTimezone", v)} />
        </Field>
        <Field label="Show times in">
          <ZoneSelect zones={zones} value={value.displayTimezone} onChange={(v) => set("displayTimezone", v)} />
        </Field>
      </div>
    </Card>
  );
}

const selectClass = "w-full rounded-md border border-border bg-background px-2 py-1.5 text-sm";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1 block text-xs text-muted">{label}</span>
      {children}
    </label>
  );
}

function ZoneSelect({ zones, value, onChange }: { zones: string[]; value: string; onChange: (v: string) => void }) {
  const list = zones.includes(value) ? zones : [value, ...zones];
  return (
    <select value={value} onChange={(e) => onChange(e.target.value)} className={selectClass}>
      {list.map((z) => (
        <option key={z} value={z}>{z}</option>
      ))}
    </select>
  );
}
