export type Period = "today" | "7d" | "30d";

export interface UsageSummary {
  period: Period;
  /** Unix milliseconds. Use the host's window instead of guessing local midnight. */
  from: number;
  until: number;
  requests: number;
  success: number;
  failed: number;
  canceled: number;
  unconfirmed: number;
  /** Requests that reported usage. Zero tokens and missing usage are distinct. */
  known: number;
  input: number | null;
  output: number | null;
  /** A subset of input, reported on cacheReported requests only. */
  cached: number | null;
  cacheReported: number;
  subscription: number;
  priced: number;
  /** Estimated subtotal. No cost grant or no priced samples means null. */
  costUSD: number | null;
  costAccess: boolean;
}

const count = (v: unknown) =>
  typeof v === "number" && Number.isSafeInteger(v) && v >= 0;

export function isSummary(
  value: unknown,
  period: Period,
): value is UsageSummary {
  if (typeof value !== "object" || !value) return false;
  const s = value as Partial<UsageSummary>;
  return (
    s.period === period &&
    [
      s.from,
      s.until,
      s.requests,
      s.success,
      s.failed,
      s.canceled,
      s.unconfirmed,
      s.known,
      s.cacheReported,
      s.subscription,
      s.priced,
    ].every(count) &&
    [s.input, s.output, s.cached].every((n) => n === null || count(n)) &&
    typeof s.costAccess === "boolean" &&
    (s.costUSD === null || (s.costAccess && Number.isFinite(s.costUSD)))
  );
}
