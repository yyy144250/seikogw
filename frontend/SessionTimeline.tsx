import { purposeName } from "./purpose";
import type { Call } from "./history";
import { fmt, outcome } from "./activity";
import { label, WireTrace } from "./WireTrace";
import { sessionChanges } from "./sessionChanges";

function observedPurpose(r: Call) {
  return purposeName(r.Purpose);
}
export function SessionTimeline({
  rows,
  open,
}: {
  rows: Call[];
  open: (row: Call) => void;
}) {
  return (
    <div>
      <div className="row">
        <h2 className="grow">请求时间线</h2>
        <small>最近优先 · 变化相对相邻请求</small>
      </div>
      <ol className="sessionTimeline">
        {rows.slice(0, 30).map((r, i) => {
          const changes = sessionChanges(r, rows[i + 1]);
          return (
            <li key={r.ID} data-outcome={r.Outcome}>
              <button
                onClick={(e) => {
                  e.currentTarget.focus({ preventScroll: true });
                  open(r);
                }}
                title="查看请求详情"
              >
                <time>
                  {new Date(r.At).toLocaleTimeString("zh-CN", {
                    hour12: false,
                  })}
                  <small>{new Date(r.At).toLocaleDateString()}</small>
                </time>
                <span>
                  <b>
                    {r.Upstream || "出站未知 · 入口 " + (r.Model || "未知")}
                  </b>
                  <small>
                    {observedPurpose(r)} ·{" "}
                    {r.CodexBuiltin ? "内置入口" : r.Path} ·{" "}
                    {r.Wire ? label(r.Wire.Inbound) : "档位未知"}
                  </small>
                </span>
                <span>
                  <b>
                    {outcome(r)} {r.Status || ""}
                  </b>
                  <small>
                    {r.Known ? fmt(r.Input + r.Output) + " tok" : "计量未知"}
                  </small>
                </span>
              </button>
              {changes.length > 0 && <small>{changes.join(" · ")}</small>}
              {r.Wire && <WireTrace wire={r.Wire} />}
            </li>
          );
        })}
      </ol>
    </div>
  );
}
