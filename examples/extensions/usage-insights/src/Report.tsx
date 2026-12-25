import type { UsageSummary } from "@seikogw/extension-sdk";

const number = new Intl.NumberFormat("zh-CN");
const formatTime = new Intl.DateTimeFormat("zh-CN", {
  month: "numeric",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});
const usd = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
  maximumFractionDigits: 6,
});

function amount(d: UsageSummary) {
  if (!d.costAccess) return "金额未授权";
  if (d.costUSD === null) return d.priced ? "金额未知" : "暂无计价";
  if (d.costUSD > 0 && d.costUSD < 0.000001) return "低于 $0.000001";
  return usd.format(d.costUSD);
}

function token(value: number | null) {
  return value === null ? "未报告" : number.format(value);
}

function Tokens({ d }: { d: UsageSummary }) {
  const total =
    d.input === null || d.output === null ? null : d.input + d.output;
  const split = total && d.input !== null ? (d.input / total) * 100 : 0;
  return (
    <section className="tokens">
      <div className="headline">
        <div>
          <h2>已报告 Token</h2>
          <strong>{token(total)}</strong>
        </div>
        <p>
          计量覆盖 {number.format(d.known)} / {number.format(d.requests)} 条
        </p>
      </div>
      {total !== null && total > 0 && (
        <svg className="split" width="100%" height="9" aria-hidden="true">
          <rect width="100%" height="9" className="out" />
          <rect width={split + "%"} height="9" className="in" />
        </svg>
      )}
      <dl className="metrics">
        <div>
          <dt>
            <i className="in" />
            输入
          </dt>
          <dd>{token(d.input)}</dd>
        </div>
        <div>
          <dt>
            <i className="out" />
            输出
          </dt>
          <dd>{token(d.output)}</dd>
        </div>
        <div>
          <dt>其中缓存读取</dt>
          <dd>{token(d.cached)}</dd>
        </div>
      </dl>
    </section>
  );
}

function Outcomes({ d }: { d: UsageSummary }) {
  const rows = [
    { name: "完成", value: d.success, key: "ok" },
    { name: "失败", value: d.failed, key: "fail" },
    { name: "取消", value: d.canceled, key: "cancel" },
    { name: "未确认", value: d.unconfirmed, key: "unsure" },
  ];
  let offset = 0;
  return (
    <section>
      <h2>请求结果</h2>
      <div className="outcomes">
        <div className="dial">
          <svg aria-hidden="true" viewBox="0 0 100 100">
            {rows.map(({ key, value }) => {
              const percent = (value / d.requests) * 100;
              const start = offset;
              offset += percent;
              return value ? (
                <circle
                  key={key}
                  className={key}
                  cx="50"
                  cy="50"
                  r="44"
                  pathLength="100"
                  strokeDasharray={percent + " 100"}
                  strokeDashoffset={-start}
                />
              ) : null;
            })}
          </svg>
          <div>
            <strong>{number.format(d.requests)}</strong>
            <p>次请求</p>
          </div>
        </div>
        <dl>
          {rows.map(({ name, key, value }) => (
            <div key={key}>
              <dt>
                <i className={key} />
                {name}
              </dt>
              <dd>{number.format(value)}</dd>
            </div>
          ))}
        </dl>
      </div>
    </section>
  );
}

function Billing({ d }: { d: UsageSummary }) {
  return (
    <section>
      <h2>已计价小计</h2>
      <strong>{amount(d)}</strong>
      <dl>
        <div>
          <dt>已计价</dt>
          <dd>{number.format(d.priced)} 次</dd>
        </div>
        <div>
          <dt>订阅</dt>
          <dd>{number.format(d.subscription)} 次</dd>
        </div>
        <div>
          <dt>其他未计价</dt>
          <dd>{number.format(d.requests - d.priced - d.subscription)} 次</dd>
        </div>
      </dl>
    </section>
  );
}

export function Report({ data: d }: { data: UsageSummary }) {
  return (
    <>
      <p className="scope">
        本机网关出口　{formatTime.format(d.from)} — {formatTime.format(d.until)}
      </p>
      {!d.requests ? (
        <section className="state" role="status">
          <h2>此时段暂无请求</h2>
          <p>试试更长的时段，或在下次正常使用网关后刷新。</p>
        </section>
      ) : (
        <>
          <Tokens d={d} />
          <div className="details">
            <Outcomes d={d} />
            <Billing d={d} />
          </div>
          <details>
            <summary>
              统计口径 · {number.format(d.cacheReported)} 条报告缓存读取
            </summary>
            <p>
              这里只统计本机出口。一次请求可能多次尝试。完成表示网关记录的响应结果，工具执行与任务交付需另行核对。
            </p>
            <p>
              Token
              只合计已上报的输入和输出，缓存读取属于输入的一部分。金额沿用请求记录时的预估单价，订阅与其他未计价请求不折算费用。
            </p>
          </details>
        </>
      )}
    </>
  );
}
