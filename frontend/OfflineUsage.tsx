import { useState } from "react";
import { Monitor } from "lucide-react";
import { api } from "./desktop";
import { Disclosure } from "./Disclosure";
import type { DesktopUI } from "./useDesktop";

type Totals = {
  Requests: number;
  Attempts: number;
  Known: number;
  Tokens: number;
  Priced: number;
  Cost: number;
};
export type Report = {
  Local: string;
  Export: string;
  Origins: Record<string, Totals>;
  Exits: Record<string, Totals>;
  Total: Totals;
};

export function OfflineUsage({ copy }: Pick<DesktopUI, "copy">) {
  const [day, date] = useState(() => new Date().toISOString().slice(0, 10));
  const [raw, edit] = useState(""),
    [report, show] = useState<Report>(),
    [note, notify] = useState(""),
    [busy, wait] = useState(false);
  function reset() {
    show(undefined);
    notify("");
  }
  async function compare() {
    wait(true);
    reset();
    try {
      show(
        await api().OfflineUsage(
          day,
          raw
            .split(/\r?\n/)
            .map((s) => s.trim())
            .filter(Boolean),
        ),
      );
    } catch (e) {
      notify(String(e));
    } finally {
      wait(false);
    }
  }
  return (
    <Disclosure icon={Monitor} title="跨设备用量核对" meta="离线">
      <p>
        同一天每台设备生成一份摘要，在汇总机每行粘贴一份。仅含随机设备编号、版本和每小时计量，不含模型名或对话。仅使用可信设备的摘要。
      </p>
      <div className="row">
        <label>
          日期（UTC）{" "}
          <input
            disabled={busy}
            type="date"
            value={day}
            onChange={(e) => {
              date(e.target.value);
              reset();
            }}
          />
        </label>
        <button disabled={!day || busy} onClick={compare}>
          {busy ? "正在读取…" : raw.trim() ? "合并并核对" : "生成本机摘要"}
        </button>
        {report && (
          <button
            onClick={async () => {
              try {
                await copy(report.Export);
                notify("已复制本机摘要");
              } catch {
                notify("复制失败");
              }
            }}
          >
            复制本机摘要
          </button>
        )}
        {raw && (
          <button
            disabled={busy}
            onClick={() => {
              edit("");
              reset();
            }}
          >
            清除外部摘要
          </button>
        )}
      </div>
      <textarea
        className="usageImport"
        aria-label="其他设备用量摘要"
        disabled={busy}
        rows={2}
        placeholder="在此粘贴其他设备的单行摘要（可选）"
        value={raw}
        onChange={(e) => {
          edit(e.target.value);
          reset();
        }}
      />
      {note && <small role="status">{note}</small>}
      {report && <UsageTable report={report} />}
      <small>
        只统计已落库的网关请求。每台设备取最新版本。未标记的第三方代理链可能重复计数。外部摘要只用于本页核对，不写入历史。
      </small>
    </Disclosure>
  );
}

export function UsageTable({
  report,
  filter,
  labels = {},
  origin = false,
}: {
  origin?: boolean;
  labels?: Record<string, string>;
  report: Report;
  filter?: string;
}) {
  return (
    <div className="offlineTable">
      <table>
        <thead>
          <tr>
            {[
              origin ? "发起设备" : "出口设备",
              "请求",
              "上游尝试",
              "已报告 Token",
              "已计价请求",
              "估算费用",
            ].map((k) => (
              <th key={k}>{k}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Object.entries(
            filter && report.Exits[filter]
              ? { [filter]: report.Exits[filter] }
              : { ...report.Exits, 合计: report.Total },
          ).map(([id, t]) => (
            <tr key={id}>
              <td title={id}>
                {id === report.Local ? "本机 · " : ""}
                {labels[id] || id.slice(0, 8)}
              </td>
              <td>{t.Requests}</td>
              <td>{t.Attempts}</td>
              <td>{t.Known ? t.Tokens.toLocaleString() : "—"}</td>
              <td>
                {t.Priced} / {t.Requests}
              </td>
              <td>{t.Priced ? "$" + t.Cost.toFixed(5) : "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
