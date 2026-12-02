import type { TFunction } from "i18next";

export function durationLabel(seconds: number, t: TFunction): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return t("common.noData");
  const parts: string[] = [];
  let remaining = seconds;
  for (const [unit, size] of [
    ["Hour", 3600],
    ["Minute", 60],
    ["Second", 1],
  ] as const) {
    const count =
      size === 1 ? Number(remaining.toFixed(9)) : Math.floor(remaining / size);
    if (count) parts.push(t("governance.duration" + unit, { count }));
    remaining -= count * size;
  }
  return parts.join(" ");
}

// Accept the same positive duration units as the schema form and Go parser.
export function durationSeconds(raw: string): number {
  const units: Record<string, number> = {
    h: 3600,
    m: 60,
    s: 1,
    ms: 0.001,
    us: 0.000001,
    µs: 0.000001,
    μs: 0.000001,
    ns: 0.000000001,
  };
  const parts = Array.from(
    raw.matchAll(/(\d+(?:\.\d+)?)(ns|us|µs|μs|ms|h|m|s)/g),
  );
  if (!parts.length || parts.map((part) => part[0]).join("") !== raw)
    return NaN;
  return parts.reduce(
    (seconds, part) => seconds + Number(part[1]) * units[part[2]],
    0,
  );
}
