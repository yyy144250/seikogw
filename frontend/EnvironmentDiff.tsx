import { ChevronRight } from "lucide-react";
import { EnvironmentActions } from "./EnvironmentActions";
import { EnvironmentMetrics } from "./EnvironmentMetrics";
import { useState } from "react";
import { api } from "./desktop";
import { Sample, useReport } from "./Explore";
import { clientName, generationLabel, transportLabel } from "./activity";
import { purposeName } from "./purpose";
import type { Baseline } from "./Baselines";

type Field = {
  Label: string;
  Before: string;
  After: string;
  State: "changed" | "same" | "unknown";
};
export type Check = {
  Request: string;
  At: number;
  Difference: {
    Changes: number;
    Gaps: number;
    Fields: Field[];
    Signal: string;
  };
};

function description(label: string, value: string) {
  if (!value) return "未核实";
  switch (label) {
    case "协议结束":
      return transportLabel({ StreamEnd: value });
    case "生成原因":
      return generationLabel(value);
    case "客户端":
      return clientName(value);
    case "调用用途":
      return purposeName(value);
    case "请求结果":
      return (
        (
          { success: "成功", failure: "失败", canceled: "取消" } as Record<
            string,
            string
          >
        )[value] || "未确认"
      );
    case "来源类型":
      return value === "subscription" ? "订阅" : value;
    default:
      return value;
  }
}

export function EnvironmentDiff({
  baseline: b,
  other = "",
}: {
  baseline: Baseline;
  other?: string;
}) {
  const [stamp, reload] = useState(0);
  const { data, notice } = useReport([b.ID, b.Request, other, stamp], () =>
    api().CompareBaseline(b.ID, b.Request, other),
  );
  const [all, set] = useState(false);
  const d = data?.Difference;
  return (
    <>
      {!other && (
        <div className="row">
          <small className="grow">
            取基线之后近 7 天同设备、客户端、用途与入口模型的最新记录
          </small>
          <button onClick={() => reload((n) => n + 1)}>重新检查</button>
        </div>
      )}
      {notice}
      {data && !data.Request && (
        <small>暂未找到后续记录。也可从其他请求详情选择这条基线。</small>
      )}
      {data?.Request && d && (
        <>
          <div className="evidence">
            <div className="row">
              <b className="grow">
                {d.Changes} 项变化 · {d.Gaps} 项未核实
              </b>
              {!other && (
                <Sample id={data.Request}>
                  {new Date(data.At).toLocaleString()} ↗
                </Sample>
              )}
            </div>
            {d.Signal && <strong className="bad">{d.Signal}</strong>}
            <small>
              仅比较两次观测。组内换线可能是正常映射，出站档位不能证明模型内部计算量。
            </small>
          </div>
          <div>
            {(all || d.Changes > 0) && (
              <div className="pair environmentHeader">
                <small>检查项</small>
                <b>基线</b>
                <b>{other ? "选中请求" : "最近请求"}</b>
              </div>
            )}
            {d.Fields.filter((f) => all || f.State === "changed").map((f) => (
              <div key={f.Label} className={"pair " + f.State}>
                <small>{f.Label}</small>
                <span>{description(f.Label, f.Before)}</span>
                <span>{description(f.Label, f.After)}</span>
              </div>
            ))}
            <button
              className="bare environmentExpand"
              aria-expanded={all}
              onClick={() => set(!all)}
            >
              <ChevronRight size={14} />
              {all ? "仅看变化" : "展开全部检查项"}
            </button>
          </div>
          {b.At !== data.At && (
            <EnvironmentMetrics baseline={b} request={data.Request} />
          )}
          <EnvironmentActions
            key={b.Request + "-" + data.Request}
            check={data}
          />
        </>
      )}
    </>
  );
}
