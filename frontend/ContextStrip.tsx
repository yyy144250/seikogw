import { buckets } from "./contextShape";
import {
  composition,
  coverage,
  jsonSize,
  type ContextReport,
} from "./contextMetrics";
import "./styles/contextProfile.css";

type Chart = NonNullable<ReturnType<typeof composition>>;

export function ContextBar({ chart }: { chart: Chart }) {
  return (
    <div className="contextBar" aria-hidden>
      {chart.rows.map(({ key, bytes }) => (
        <i key={key} data-part={key} style={{ flexGrow: bytes }} />
      ))}
    </div>
  );
}

export function dominantLabel(chart: Chart) {
  const parts = chart.leaders.map(({ key }) => buckets[key]).join("、");
  const label = chart.leaders.length > 1 ? "并列最高，各占 " : "占比最高 · ";
  return parts + label + chart.leaders[0].percent;
}

export function DailyContext({
  profile,
  compact,
}: {
  profile?: ContextReport;
  compact?: boolean;
}) {
  if (!profile) return null;
  const chart = profile.Measured && composition(profile.Total);
  if (!chart)
    return <small>今日上下文缺少结构记录 · {coverage(profile)}</small>;
  const size = jsonSize(chart.total);
  const leader = dominantLabel(chart);
  return compact ? (
    <small>
      今日上下文 {size} · {leader} · {coverage(profile)}
    </small>
  ) : (
    <div className="dailyContext">
      <div className="row">
        <b className="grow">{leader}</b>
        <small>今日入口 JSON 共 {size} · {coverage(profile)}</small>
      </div>
      <ContextBar chart={chart} />
    </div>
  );
}
