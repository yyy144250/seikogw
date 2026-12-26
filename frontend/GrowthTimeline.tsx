import { GrowthDetail } from "./GrowthDetail";
import { useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { Panel } from "./Panel";
import { jsonSize } from "./contextMetrics";
import {
  checkedPage,
  firstSelection,
  type GrowthSummary,
} from "./sessionGrowth";
import { GrowthChart } from "./GrowthChart";
import type { Metric } from "./growthPlot";
import "./styles/growthTimeline.css";

export function GrowthTimeline({
  session,
  snapshot,
  summary,
  legacy,
  initialIndex,
  close,
}: {
  session: string;
  snapshot: number;
  summary: GrowthSummary;
  legacy: number;
  initialIndex?: number;
  close: () => void;
}) {
  const [selected, select] = useState(() =>
    firstSelection(summary, initialIndex),
  );
  const [anchor, load] = useState(selected);
  const [attempt, retry] = useState(0);
  const [metric, setMetric] = useState<Metric>("json");
  const { Requests: total, Rise, Fall, Compared } = summary;
  const { data: page, notice } = useReport(
    [session, snapshot, anchor, attempt],
    async () =>
      checkedPage(
        await api().SessionGrowth(session, snapshot, anchor),
        snapshot,
        total,
        anchor,
      ),
  );
  const end = page ? page.Start + page.Points.length - 1 : 0;
  function jump(index: number) {
    if (!page || index < page.Start || index > end) load(index);
    select(index);
  }

  return (
    <Panel title="上下文增长时间线" close={close}>
      <section className="growthTimeline">
        <div className="growthNav">
          <span>整段会话 · {total.toLocaleString()} 次请求</span>
          <span>
            {total === 1 ? (
              "还没有相邻请求"
            ) : (
              <>
                可比较 {Compared.toLocaleString()} /{" "}
                {(total - 1).toLocaleString()} 对相邻请求
              </>
            )}
          </span>
        </div>
        <div
          className="growthJumps"
          role="group"
          aria-label="按入口 JSON 体积变化定位"
        >
          {Rise && (
            <button
              aria-pressed={selected === Rise.Index}
              onClick={() => jump(Rise.Index)}
            >
              {metric === "input" && "JSON "}最大增长{" "}
              <b>+{jsonSize(Rise.Delta)}</b>
            </button>
          )}
          {Fall && (
            <button
              aria-pressed={selected === Fall.Index}
              onClick={() => jump(Fall.Index)}
            >
              {metric === "input" && "JSON "}最大回落{" "}
              <b>−{jsonSize(-Fall.Delta)}</b>
            </button>
          )}
          <button aria-pressed={selected === total} onClick={() => jump(total)}>
            最近请求
          </button>
        </div>
        {page ? (
          <>
            <GrowthChart
              points={page.Points}
              selected={selected - page.Start}
              onSelect={(i) => select(page.Start + i)}
              metric={metric}
              setMetric={setMetric}
            />
            {total > page.Size && (
              <div className="growthNav">
                <span>
                  第 {page.Start}–{end} 次 · 纵轴按本页缩放
                </span>
                <div>
                  <button
                    disabled={page.Start === 1}
                    onClick={() => jump(page.Start - 1)}
                  >
                    <ChevronLeft />
                    前一页
                  </button>
                  <button
                    disabled={end === total}
                    onClick={() => jump(end + 1)}
                  >
                    后一页
                    <ChevronRight />
                  </button>
                </div>
              </div>
            )}
            <GrowthDetail
              key={selected}
              page={page}
              index={selected}
              session={session}
              snapshot={snapshot}
            />
          </>
        ) : (
          <div className="growthNav">
            {notice}
            <button onClick={() => retry(attempt + 1)}>重新读取</button>
          </div>
        )}
        <small>
          按请求开始时间排序。增长和回落按入口 JSON 字节比较，不能换算成 Token
          或费用。
          {legacy > 0 &&
            "含旧分类记录，部分工具结果计入消息。不同分类版本之间不计算增减。"}
        </small>
      </section>
    </Panel>
  );
}
