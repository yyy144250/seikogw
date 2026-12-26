import { useLayoutEffect, useRef, useState } from "react";
import type { GrowthPoint } from "./sessionGrowth";
import { buckets } from "./contextShape";
import {
  growthPlot,
  indexTicks,
  moveColumn,
  parts,
  type Metric,
} from "./growthPlot";
import "./styles/contextProfile.css";
import "./styles/growthChart.css";

const metrics = { json: "入口 JSON", input: "上游输入 Token" } as const;
const date = new Intl.DateTimeFormat("zh-CN", {
  dateStyle: "short",
  timeStyle: "medium",
  hour12: false,
});

function timestamp(at: number) {
  return at > 0 && at <= 8640000000000000 ? date.format(at) : "时间未知";
}

export function GrowthChart({
  points,
  selected,
  onSelect,
  metric,
  setMetric,
}: {
  metric: Metric;
  setMetric: (m: Metric) => void;
  points: GrowthPoint[];
  selected: number;
  onSelect: (index: number) => void;
}) {
  const [hover, preview] = useState<number>();
  const plot = useRef<HTMLDivElement>(null);
  const [width, resize] = useState(0);
  useLayoutEffect(() => {
    const observer = new ResizeObserver(([entry]) =>
      resize(entry.contentRect.width),
    );
    observer.observe(plot.current!);
    return () => observer.disconnect();
  }, []);

  const { columns, ticks, unit, gap } = growthPlot(points, metric);
  const digits = String(points.at(-1)?.Index ?? 1).length;
  const visible = indexTicks(points.length, width, digits);
  const current = columns[hover ?? selected] ?? columns[selected];
  const missing = columns.some((c) => c.value === null);

  return (
    <div className="growthChart">
      <div className="growthTools">
        <div className="row segments" role="group" aria-label="选择纵轴指标">
          {(["json", "input"] as const).map((key) => (
            <button
              type="button"
              key={key}
              aria-pressed={metric === key}
              onClick={() => setMetric(key)}
            >
              {metrics[key]}
            </button>
          ))}
        </div>
        <span>← → 切换请求</span>
      </div>
      <div className="growthReadout">
        <span>{unit}</span>
        {current && (
          <>
            <strong>第 {current.point.Index} 次</strong>
            <time>{timestamp(current.point.At)}</time>
            <strong>{current.label}</strong>
          </>
        )}
      </div>
      <div
        className="growthPlot"
        ref={plot}
        role="group"
        aria-label={metrics[metric] + "，按请求序号排列"}
        style={{ marginRight: digits * 4 }}
      >
        {ticks.map((tick, i) => (
          <span
            className="growthRule"
            aria-hidden
            key={i}
            style={{ bottom: (i * 100) / (ticks.length - 1) + "%" }}
          >
            <span>{tick}</span>
          </span>
        ))}
        <span className="growthAxis">请求序号</span>
        {columns.map(({ point, label, height }, i) => {
          const shape = metric === "json" && point.Shape;
          const description = [
            "第 " + point.Index + " 次请求",
            timestamp(point.At),
            metrics[metric] + " " + label,
            ...(shape
              ? parts.map(
                  (k) =>
                    buckets[k] +
                    " " +
                    shape[k].toLocaleString("zh-CN") +
                    " 字节",
                )
              : []),
          ].join(" · ");
          return (
            <button
              type="button"
              key={point.ID}
              data-index={point.Index}
              aria-pressed={selected === i}
              tabIndex={selected === i ? 0 : -1}
              aria-label={description}
              title={description}
              onMouseEnter={() => preview(i)}
              onMouseLeave={() => preview(undefined)}
              onFocus={() => preview(undefined)}
              onClick={() => onSelect(i)}
              onKeyDown={(event) => {
                const next = moveColumn(event.key, i, columns.length);
                if (next === undefined) return;
                event.preventDefault();
                onSelect(next);
                plot.current!.querySelectorAll("button")[next].focus();
              }}
            >
              {height === null ? (
                <span className="growthGap">–</span>
              ) : height === 0 ? (
                <span className="growthZero" />
              ) : (
                <span className="contextBar" style={{ height: height + "%" }}>
                  {shape ? (
                    parts.map((key) => (
                      <i
                        key={key}
                        data-part={key}
                        style={{ flexGrow: shape[key] }}
                      />
                    ))
                  ) : (
                    <i className="growthInput" />
                  )}
                </span>
              )}
              {visible.includes(i) && (
                <span className="growthNumber">{point.Index}</span>
              )}
            </button>
          );
        })}
      </div>
      <div className="contextLegend">
        {metric === "json" ? (
          parts.map((key) => (
            <span key={key}>
              <span className="contextBar">
                <i data-part={key} />
              </span>
              {buckets[key]}
            </span>
          ))
        ) : (
          <span>
            <i className="growthInput" />
            上游上报的输入 Token
          </span>
        )}
        {missing && <span>– {gap}</span>}
        {columns.some((c) => c.value === 0) && (
          <span>
            <i className="growthZero" />
            实测为零
          </span>
        )}
      </div>
    </div>
  );
}
