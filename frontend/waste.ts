import type { Call } from "./history";
export function waste(rows: Call[]) {
  return rows
    .filter((r) => r.RepeatedBytes > 0 || r.Growth >= 4096)
    .sort((a, b) => b.RepeatedBytes - a.RepeatedBytes || b.Growth - a.Growth)
    .slice(0, 5);
}
