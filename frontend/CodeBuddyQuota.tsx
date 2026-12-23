// CodeBuddyQuota.tsx：用用户当场输入的令牌查询企业额度，在本机记录每把查询密钥的月消费趋势。
import { Disclosure } from "./Disclosure";
import { Gauge } from "lucide-react";
import { useState } from "react";
import { api } from "./desktop";
export type Point = { At: number; Used: number; Total: number | null };
export type Quota = {
  Used: number | null; // 已用额度。查询失败时为空
  Total: number | null; // 总额度
  Daily: number | null; // 当日已用
  DailyEnabled: boolean | null; // 是否启用日限额
  Products: { Name: string; Limit: number | null }[] | null; // 分产品额度
};
const yuan = (v: number | null) =>
  v == null ? "暂不可见" : "¥" + v.toFixed(2);
export function CodeBuddyQuota() {
  const [points, plot] = useState<Point[]>([]);
  const [key, setKey] = useState(""),
    [q, set] = useState<Quota>(),
    [error, fail] = useState(""),
    [busy, wait] = useState(false);
  async function query() {
    wait(true);
    fail("");
    set(undefined);
    setKey("");
    try {
      const r = await api().TencentUsage(key.trim());
      set(r.Quota);
      plot(r.History || []);
    } catch (e) {
      fail(String(e));
    } finally {
      wait(false);
    }
  }
  const balance =
    q && q.Total != null && q.Used != null
      ? Math.round((q.Total - q.Used) * 100) / 100
      : null;
  return (
    <div>
      <p>
        CodeBuddy · Chat Completions。模型密钥用 ck_，Codex 请求经 Chat 转换。
      </p>
      <Disclosure icon={Gauge} title="查询企业额度" meta="可选">
        <p>
          仅查询 tai
          密钥对应账号，与模型密钥独立。查询后清空输入，本机按查询密钥指纹保存最近
          720 个金额快照。日限额和产品限额仅显示配置值。
        </p>
        <div className="row">
          <input
            type="password"
            autoComplete="off"
            placeholder="tai… 用量查询密钥"
            value={key}
            onChange={(e) => setKey(e.target.value)}
          />
          <button disabled={!key.trim() || busy} onClick={query}>
            {busy ? "查询中…" : "查询额度"}
          </button>
        </div>
        {error && <p className="error">{error}</p>}
        {q && (
          <>
            {points.length > 0 && (
              <details>
                <summary>月消费趋势 · {points.length} 次采样</summary>
                <div style={{ maxHeight: 210, overflow: "auto" }}>
                  {points
                    .slice()
                    .reverse()
                    .map((v) => (
                      <div className="row" key={v.At}>
                        <small>{new Date(v.At * 1000).toLocaleString()}</small>
                        <progress
                          value={v.Used}
                          max={Math.max(v.Total ?? 0, v.Used, 1)}
                        />
                        <small>
                          {yuan(v.Used)} / {yuan(v.Total)}
                        </small>
                      </div>
                    ))}
                </div>
              </details>
            )}
            <p>
              本月已用 {yuan(q.Used)} · 总额度 {yuan(q.Total)} ·{" "}
              {balance != null && balance < 0
                ? "超额 " + yuan(-balance)
                : "剩余 " + yuan(balance)}
            </p>
            {balance != null && q.Total != null && q.Total > 0 && (
              <progress
                aria-label="本月剩余比例"
                value={Math.max(0, balance)}
                max={q.Total}
              />
            )}
            <p>
              日限额{" "}
              {q.DailyEnabled === false
                ? "未开启"
                : q.DailyEnabled
                  ? yuan(q.Daily)
                  : "暂不可见"}
            </p>
            <p>
              产品限额{" "}
              {q.Products?.map((p) => p.Name + " " + yuan(p.Limit)).join(
                " · ",
              ) ?? "暂不可见"}
              {q.Products?.length === 0 && "未开启"}
            </p>
          </>
        )}
      </Disclosure>
    </div>
  );
}
