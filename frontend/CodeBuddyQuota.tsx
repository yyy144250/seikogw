// CodeBuddyQuota.tsx：用用户当场输入的令牌查询企业额度，查询结果不写入本地库。
import { useState } from "react";
import { api } from "./desktop";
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
      set(await api().CodeBuddyQuota(key.trim()));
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
      <details>
        <summary>查询企业额度（可选）</summary>
        <p>
          仅查询 tai
          密钥对应账号，查询后清空，不保存。日限额和产品限额仅显示配置值。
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
      </details>
    </div>
  );
}
