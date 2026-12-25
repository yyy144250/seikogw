import { EnvironmentDiff } from "./EnvironmentDiff";
import { useState } from "react";
import { ScanLine } from "lucide-react";
import { Panel } from "./Panel";
import { api } from "./desktop";
import { Sample, useReport } from "./Explore";
import { clientName } from "./activity";
import type { Call } from "./history";
import "./styles/baselines.css";

export type Baseline = {
  ID: number;
  Name: string;
  Request: string;
  Client: string;
  Entry: string;
  Target: string;
  ProjectID: string;
  At: number;
};

export function EnvironmentCheck({ row }: { row?: Call }) {
  const [open, show] = useState(false);
  return (
    <>
      <button
        id={row ? undefined : "environment-check"}
        className="incidentFilter"
        onClick={() => show(true)}
      >
        <ScanLine />
        {row ? "核对环境 / 保存基线" : "环境检查"}
      </button>
      {open && (
        <Panel title="环境检查" close={() => show(false)}>
          <Baselines row={row} />
        </Panel>
      )}
    </>
  );
}

function Baselines({ row }: { row?: Call }) {
  const [stamp, reload] = useState(0);
  const { data, notice } = useReport(stamp, () => api().Baselines());
  const [id, select] = useState(0);
  const b =
    data?.find((x) => x.ID === id) ??
    data?.find(
      (x) =>
        row &&
        x.Client === row.Client &&
        x.Entry === row.Model &&
        x.Target === row.Upstream,
    ) ??
    data?.find(
      (x) => row && x.Client === row.Client && x.Entry === row.Model,
    ) ??
    data?.[0];
  const [name, set] = useState("");
  const [action, ask] = useState("");
  const [busy, wait] = useState(false);
  const [message, say] = useState("");
  const eligible =
    row?.Client &&
    row.Outcome === "success" &&
    row.StreamRequested !== undefined &&
    (row.StreamEnd === "complete" || row.StreamEnd === "none");
  async function save() {
    if (busy || (!row && action !== "delete")) return;
    wait(true);
    say("");
    try {
      if (action === "delete" && b) {
        await api().DeleteBaseline(b.ID);
        select(0);
        say("基线已删除，原请求仍然保留。");
      } else if (row) {
        select(
          await api().SaveBaseline(
            action === "replace" && b ? b.ID : 0,
            name.trim(),
            row.ID,
          ),
        );
        set("");
        say("已在本机保存这次请求。");
      }
      ask("");
      reload((n) => n + 1);
    } catch (e) {
      say(String(e));
    } finally {
      wait(false);
    }
  }
  return (
    <div className="baselineView">
      {row && (
        <div className="evidence">
          <b>选中请求 · {row.Model}</b>
          <small>
            {clientName(row.Client)} · {new Date(row.At).toLocaleString()}
          </small>
          {eligible && (
            <div className="row">
              <input
                className="grow"
                value={name}
                maxLength={80}
                placeholder="基线名称（请勿填写账号或密钥）"
                aria-label="基线名称"
                onChange={(e) => {
                  ask("");
                  set(e.target.value);
                }}
              />
              <button
                disabled={busy || !name.trim() || !data || !!action}
                onClick={save}
              >
                保存为新基线
              </button>
            </div>
          )}
          {!eligible && (
            <small>
              仅可保存来自已识别客户端、确认完成且无异常的网关请求。
            </small>
          )}
        </div>
      )}
      {notice}
      {data && !b && (
        <p>
          还没有基线。打开一次正常的网关请求，选择「保存为新基线」。基线随原记录保留，仅代表当次观察。
        </p>
      )}
      {b && (
        <>
          <div className="row">
            <label htmlFor="saved-baseline">本机基线</label>
            <select
              id="saved-baseline"
              className="grow"
              value={b.ID}
              disabled={busy}
              onChange={(e) => {
                select(+e.target.value);
                ask("");
                say("");
              }}
            >
              {data?.map((x) => (
                <option key={x.ID} value={x.ID}>
                  {x.Name} · {clientName(x.Client)} · {x.Entry}
                </option>
              ))}
            </select>
            {eligible && row && row.ID !== b.Request && (
              <button
                disabled={busy}
                onClick={() => {
                  set(b.Name);
                  ask("replace");
                }}
              >
                更新为选中请求
              </button>
            )}
            <button
              className="bare"
              disabled={busy}
              onClick={() => ask("delete")}
            >
              删除
            </button>
          </div>
          {row &&
            (b.Client !== row.Client ||
              b.Entry !== row.Model ||
              b.Target !== row.Upstream) && (
              <small>
                所选基线与本次请求的客户端、入口或出站目标不同，请先核对差异。
              </small>
            )}
          <div className="row">
            <small className="grow">
              {b.Entry} → {b.Target} · {new Date(b.At).toLocaleString()}{" "}
              {b.ProjectID && " · 项目 " + b.ProjectID}
            </small>
            <Sample id={b.Request}>查看基线请求</Sample>
          </div>
          {action && (
            <div className="row">
              <b className="grow">
                {action === "delete" ? "删除" : "替换"}「{b.Name}」？
              </b>
              <button disabled={busy} onClick={() => ask("")}>
                取消
              </button>
              <button disabled={busy} onClick={save}>
                确认{action === "delete" ? "删除" : "替换"}
              </button>
            </div>
          )}
          {b.Request !== row?.ID && (
            <EnvironmentDiff baseline={b} other={row?.ID} />
          )}
        </>
      )}
      {message && <small role="status">{message}</small>}
    </div>
  );
}
