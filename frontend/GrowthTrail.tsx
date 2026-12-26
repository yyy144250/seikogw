import { useState } from "react";
import { ArrowRight } from "lucide-react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { SessionSample } from "./SessionFindings";
import { jsonSize, carrySummary } from "./contextMetrics";
import { carryLinks } from "./sessionGrowth";
import "./styles/growthTrail.css";

type Scope = { session: string; snapshot: number; id: string };

export function GrowthTrail(scope: Scope) {
  const [shown, show] = useState(false);
  return (
    <div className="growthTrail">
      {shown ? (
        <Trail {...scope} />
      ) : (
        <button onClick={() => show(true)}>
          追踪工具结果 <ArrowRight />
        </button>
      )}
    </div>
  );
}

function Trail({ session, snapshot, id }: Scope) {
  const [attempt, retry] = useState(0);
  const { data, notice } = useReport([session, snapshot, id, attempt], () =>
    api().SessionCarryTrail(session, snapshot, id),
  );
  if (!data)
    return (
      <div className="growthNav">
        {notice}
        <button onClick={() => retry(attempt + 1)}>重新读取</button>
      </div>
    );
  return (
    <>
      <strong>{carrySummary(data)}</strong>
      {!!data.NewResults && data.Repeats > 0 && (
        <small>下次可尝试只返回相关行，减少后续请求附带的内容。</small>
      )}
      {data.Items?.map((item, i) => (
        <div className="growthNav" key={i}>
          <span>
            <bdi>{item.Name === "unknown" ? "工具名未知" : item.Name}</bdi>
            {" · "}单份 {item.Bytes ? jsonSize(item.Bytes) : "大小未知"}
            {" · "}后续携带 {item.Repeats} 次
            {item.RepeatedBytes > 0 && " · " + jsonSize(item.RepeatedBytes)}
          </span>
          <div>
            {carryLinks(item).map((link) => (
              <SessionSample
                secondary
                key={link.id}
                session={session}
                snapshot={snapshot}
                id={link.id}
              >
                {link.label}
              </SessionSample>
            ))}
          </div>
        </div>
      ))}
      <small>
        按开始时间排序，只追踪本次首次看到的结果。
        {data.ExistingResults > 0 &&
          "已在之前出现的 " + data.ExistingResults + " 份不再追踪。"}
        一份结果在一次请求中只计一次。多份分别计次，无法据此判断工具重复执行。
        {data.NewResults > 3 && "明细只显示前三份。"}
      </small>
      {data.Partial && (
        <small>
          部分请求缺少完整工具记录，首次出现和携带次数仅限可确认的部分。
        </small>
      )}
    </>
  );
}
