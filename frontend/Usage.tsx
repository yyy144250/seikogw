// 用量分析按来源和视图展示历史记录。当前网关进程的独立统计保留在概览末尾。
import { OfflineUsage } from "./OfflineUsage";
import { Disclosure } from "./Disclosure";
import {
  Activity,
  Unplug,
  ArrowDownLeft,
  ArrowUpRight,
  Clock3,
  RotateCw,
} from "lucide-react";

import { metrics } from "./common";
import { History } from "./history";
import "./styles/usage.css";
import type { DesktopUI } from "./useDesktop";
export function Usage({
  state,
  running,
  usage,
  copy,
  run,
}: Pick<DesktopUI, "state" | "running" | "usage" | "run" | "copy">) {
  return (
    <>
      <History
        offline={<OfflineUsage copy={copy} />}
        names={new Map(state?.Providers.map((p) => [p.ID, p.Name])).set(
          -2,
          "ChatGPT 订阅",
        )}
        active={state?.Task.Name || ""}
        task={state?.Task}
        running={!!running}
        run={run}
      >
        <Disclosure
          icon={Activity}
          title="本次共享入口统计"
          meta="不受筛选影响"
        >
          <p>不含独立任务和专用客户端入口。按网关状态码统计，不能确认流式结束。重启后清零，不保存对话正文。</p>
          {metrics([
            [Activity, "请求次数", usage.Requests ?? 0],
            [ArrowDownLeft, "输入 Token", usage.Input ?? 0],
            [ArrowUpRight, "输出 Token", usage.Output ?? 0],
          ])}
          {metrics([
            [RotateCw, "重试次数", usage.Retries ?? 0],
            [Unplug, "失败次数", usage.Failures ?? 0],
            [
              Clock3,
              "平均首段耗时",
              usage.FirstMS ? usage.FirstMS.toFixed(1) + " ms" : "—",
            ],
          ])}
          <article>
            <h2>Token 构成</h2>
            <div className="meter">
              <div
                style={{
                  width:
                    (100 * usage.Input) / (usage.Input + usage.Output || 1) +
                    "%",
                }}
              />
              <i style={{ flex: usage.Output ? 1 : 0 }} />
            </div>
            <p>蓝色为输入，青色为输出。仅汇总上游已报告的用量。</p>
          </article>
        </Disclosure>
      </History>
    </>
  );
}
