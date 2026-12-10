export const DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

export function formatDateTime(iso: string, timeZone: string): string {
  return new Intl.DateTimeFormat("en-GB", {
    timeZone,
    weekday: "short",
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(new Date(iso));
}

export function formatRunsPerDay(perDay: number): string {
  if (perDay === 0) return "—";
  if (perDay >= 1) return `${Number.isInteger(perDay) ? perDay : perDay.toFixed(1)}/day`;
  const perWeek = perDay * 7;
  return `${Number.isInteger(perWeek) ? perWeek : perWeek.toFixed(1)}/week`;
}

export function browserTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
}

let zoneCache: string[] | null = null;

/** Every IANA zone the browser knows. Cached, so it is safe as a useSyncExternalStore snapshot. */
export function allTimeZones(): string[] {
  if (!zoneCache) {
    const zones = typeof Intl.supportedValuesOf === "function" ? Intl.supportedValuesOf("timeZone") : [];
    zoneCache = zones.includes("UTC") ? zones : ["UTC", ...zones];
  }
  return zoneCache;
}

export const SERVER_ZONES = ["UTC"];

export function hourLabel(h: number): string {
  return String(h).padStart(2, "0");
}
