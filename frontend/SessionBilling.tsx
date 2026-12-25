import { fmt, usd, type Activity } from "./activity";
import "./styles/sessionBilling.css";

type Charge = { Tokens: number; Samples: number; Amount: number };
type Cache = {
  Samples: number;
  Zero: number;
  Missing: number;
  Conflicts: number;
  Read: number;
  Input: number;
  Ratio: number | null;
};
export type Billing = {
  Cache: Cache;
  SubscriptionCache: Cache;
  Input: Charge;
  Read: Charge;
  Output: Charge;
  Unexplained: number;
  NoPrice: number;
  Incomplete: number;
  Comparable: number;
  ReadDelta: number;
};

function Amount({ name, charge }: { name: string; charge: Charge }) {
  return (
    <tr>
      <th scope="row">{name}</th>
      <td>{charge.Samples ? fmt(charge.Tokens) : "—"}</td>
      <td>{fmt(charge.Samples)}</td>
      <td>{charge.Samples ? usd(charge.Amount) : "—"}</td>
    </tr>
  );
}
const signed = (v: number) => (v < 0 ? "−" : "") + usd(Math.abs(v));
export function SessionBilling({
  billing: b,
  totals: t,
}: {
  billing: Billing;
  totals: Activity["Totals"];
}) {
  const c = b.Cache;
  return (
    <details className="sessionBilling">
      <summary>
        费用拆分与缓存 ·{" "}
        {c.Ratio == null
          ? "读取占比未知"
          : "有效输入中读取 " + (c.Ratio * 100).toFixed(1) + "%"}
      </summary>
      <div>
        {c.Samples} 条有效上报（含 {c.Zero} 条明确为零） · {c.Missing} 条未报告
        · {c.Conflicts} 条数据冲突
      </div>
      {!!c.Samples && (
        <div>
          同一批请求中，缓存读取 {fmt(c.Read)} tok / 输入 {fmt(c.Input)} tok。
        </div>
      )}
      {!!t.Priced && (
        <>
          <table aria-label="按请求记录的历史价格拆分">
            <thead>
              <tr>
                <th>已计价部分</th>
                <th>Token</th>
                <th>请求数</th>
                <th>估算金额</th>
              </tr>
            </thead>
            <tbody>
              <Amount name="普通输入" charge={b.Input} />
              <Amount name="缓存读取" charge={b.Read} />
              <Amount name="输出" charge={b.Output} />
              <tr>
                <th scope="row">未解释差额</th>
                <td colSpan={2}></td>
                <td>{signed(b.Unexplained)}</td>
              </tr>
            </tbody>
            <tfoot>
              <tr>
                <th scope="row">记录小计</th>
                <td></td>
                <td>{fmt(t.Priced)}</td>
                <td>{usd(t.Cost)}</td>
              </tr>
            </tfoot>
          </table>
          <small>
            逐条使用当时单价。普通输入按输入减缓存读取计算，缓存写入已含在输入中，推理已含在输出中。
            {b.Incomplete} 条无法完整拆分。差额为记录小计减去可解释金额。
          </small>
        </>
      )}
      {!!b.NoPrice && (
        <div>{b.NoPrice} 条非订阅请求已报告用量，但缺少可用报价。</div>
      )}
      {!!t.Subscription && (
        <div>订阅单列 {t.Subscription} 次，不折算金额或剩余额度。</div>
      )}
      {!!t.Priced && (
        <div>
          {b.Comparable
            ? "读取差价估算 " +
              signed(b.ReadDelta) +
              " · " +
              b.Comparable +
              " 条可比。按普通输入单价减缓存单价计算，未计写入附加费，不代表账单节省。"
            : "没有同时具备可靠缓存数据和可比报价的请求。"}
        </div>
      )}
      <small>
        保留失败和取消请求的已报告用量。多次尝试只计一次请求，无法按尝试分摊费用。
      </small>
    </details>
  );
}
