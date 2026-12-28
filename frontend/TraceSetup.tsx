import { useState } from "react";
import { Code2, FlaskConical, KeyRound } from "lucide-react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { Panel } from "./Panel";
import type { TraceScope } from "./traceRun";
import "./styles/traceSetup.css";

const example = { app: "review-agent", environment: "demo" };
const demoPrice = {
  provider: "openai",
  model: "demo-mini",
  input: 2,
  cached: 1,
  output: 4,
};
type Price = typeof demoPrice;
type Props = {
  close: () => void;
  scopes: TraceScope[];
  selected?: TraceScope;
  registered: (scope: TraceScope) => void;
};
type Actions = {
  scope: TraceScope;
  demo: boolean;
  busy: boolean;
  setBusy: (busy: boolean) => void;
};

function same(a: TraceScope, b: TraceScope) {
  return a.app === b.app && a.environment === b.environment;
}

function validID(value: string) {
  return (
    /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$/.test(value) &&
    !/(?:^|[^a-z0-9])sk-|[0-9a-f]{64}/i.test(value)
  );
}

export function TraceSetup({ close, scopes, selected, registered }: Props) {
  const own = selected?.app && !same(selected, example) ? selected : undefined;
  const [demo, setDemo] = useState(!own);
  const [custom, setCustom] = useState({
    app: own?.app ?? "",
    environment: own?.environment ?? "dev",
  });
  const [busy, setBusy] = useState(false);
  const scope = demo ? example : custom;
  const valid = validID(scope.app) && validID(scope.environment);
  const known = scopes.some((s) => same(s, scope));
  return (
    <Panel
      title="接入 AI 应用"
      close={() => {
        if (!busy) close();
      }}
      scrollKey={demo}
    >
      <div className="traceSetup">
        <div className="row">
          <div className="row switcher" role="group" aria-label="接入方式">
            <button
              disabled={busy}
              aria-pressed={demo}
              onClick={() => setDemo(true)}
            >
              <FlaskConical />
              示例应用
            </button>
            <button
              disabled={busy}
              aria-pressed={!demo}
              onClick={() => setDemo(false)}
            >
              <Code2 />
              自己的应用
            </button>
          </div>
          <p>请先在主页面「开启采集」，本机需安装 Node.js 22 或更高版本。</p>
        </div>
        <section>
          <h2>1　{demo ? "review-agent / demo" : "选择应用与环境"}</h2>
          {demo ? (
            <p>
              在 SeikoGW 源码根目录运行。示例使用本地模拟模型，会写入 4
              次运行记录。
            </p>
          ) : (
            <>
              <div className="traceSetupFields">
                {(["app", "environment"] as const).map((key) => (
                  <label key={key}>
                    {key === "app" ? "应用名" : "环境"}
                    <input
                      disabled={busy}
                      spellCheck={false}
                      autoComplete="off"
                      placeholder={key === "app" ? "my-agent" : "dev"}
                      value={custom[key]}
                      aria-invalid={!!custom[key] && !validID(custom[key])}
                      onChange={(e) =>
                        setCustom({ ...custom, [key]: e.target.value })
                      }
                    />
                  </label>
                ))}
              </div>
              <p>
                每项限 1–64
                个字符，以英文字母或数字开头，可含点、下划线和短横线。请勿填写密钥。
              </p>
            </>
          )}
        </section>
        {valid && (
          <Connection
            key={JSON.stringify([demo, scope])}
            {...{ demo, scope, known, busy, setBusy, registered }}
          />
        )}
      </div>
    </Panel>
  );
}

function Connection({
  scope,
  demo,
  known,
  busy,
  setBusy,
  registered,
}: Actions & Pick<Props, "registered"> & { known: boolean }) {
  const [confirm, setConfirm] = useState(false);
  const [copied, setCopied] = useState(false);
  const [error, fail] = useState(false);
  const exists = known || copied;

  async function issue(rotate: boolean) {
    setBusy(true);
    fail(false);
    try {
      await api().TraceRegister(scope, rotate);
      setCopied(true);
      registered(scope);
    } catch {
      fail(true);
    } finally {
      setConfirm(false);
      setBusy(false);
    }
  }

  return (
    <>
      <section>
        <h2>2　准备采集令牌 {exists && <span className="ok">已注册</span>}</h2>
        {exists && !copied && !confirm && (
          <p>
            已有令牌可直接设置
            SEIKO_TRACE_TOKEN，跳过复制。仅在丢失或泄露时更换。
          </p>
        )}
        {(!exists || confirm) && (
          <>
            <p>
              新令牌只复制一次，会覆盖剪贴板。请先将这行命令粘到 macOS
              终端，暂不执行。
            </p>
            <pre>
              {demo
                ? 'SEIKO_TRACE_TOKEN="$(pbpaste)" bash scripts/trace-agent.sh --send'
                : 'seiko_token="$(pbpaste)"'}
            </pre>
          </>
        )}
        <div className="row">
          {confirm ? (
            <>
              <span className="bad" role="alert">
                旧令牌会立即失效，所有使用它的应用都需更新。
              </span>
              <button disabled={busy} onClick={() => setConfirm(false)}>
                取消
              </button>
              <button disabled={busy} onClick={() => issue(true)}>
                确认更换并复制新令牌
              </button>
            </>
          ) : exists ? (
            <button disabled={busy} onClick={() => setConfirm(true)}>
              更换令牌…
            </button>
          ) : (
            <button
              className="primary"
              disabled={busy}
              onClick={() => issue(false)}
            >
              <KeyRound />
              注册并复制令牌
            </button>
          )}
          {error ? (
            <p className="error" role="alert">
              未能完成操作。请刷新应用列表并检查剪贴板，再打开「接入与单价」。
            </p>
          ) : (
            copied &&
            !confirm && (
              <p role="status">
                已复制。
                {demo
                  ? "保存单价后再按回车。"
                  : "现在按回车，将令牌存入当前终端变量。"}
                请妥善保存令牌，用后清空剪贴板。
              </p>
            )
          )}
        </div>
      </section>
      {exists && <Rates {...{ scope, demo, busy, setBusy }} />}
      {exists &&
        (demo ? (
          <section>
            <h2>4　上报并检查结果</h2>
            {!copied && (
              <>
                <p>已设置 SEIKO_TRACE_TOKEN 时，直接运行下方命令。</p>
                <pre>bash scripts/trace-agent.sh --send</pre>
              </>
            )}
            <p>
              完成后关闭指南，点「刷新」。筛选 review 查看成功成本，选
              review-incomplete 对比用量缺失的运行。
            </p>
          </section>
        ) : (
          <Install {...scope} copied={copied} />
        ))}
    </>
  );
}

function Rates(props: Actions) {
  const { data, notice } = useReport(
    props.scope,
    async () => (await api().TracePrices(props.scope)) ?? [],
  );
  return (
    <section>
      <h2>
        3　模型单价 <span>美元 / 百万 Token</span>
      </h2>
      <p>
        提供商和模型须与上报值完全一致。保存后仅影响之后收到的运行，历史费用保持不变。
      </p>
      {data ? <PriceEditor {...props} initial={data} /> : notice}
    </section>
  );
}

const amounts = {
  input: "普通输入",
  cached: "缓存输入",
  output: "输出",
} as const;

function PriceEditor({
  scope,
  demo,
  busy,
  setBusy,
  initial,
}: Actions & { initial: Price[] }) {
  const [rows, setRows] = useState(initial);
  const [name, setName] = useState(
    demo
      ? { provider: demoPrice.provider, model: demoPrice.model }
      : { provider: "openai", model: "" },
  );
  const [status, show] = useState("");
  const current = rows.find(
    (p) => p.provider === name.provider && p.model === name.model,
  );
  const price = current ?? (demo ? demoPrice : undefined);

  async function save(form: HTMLFormElement) {
    const values = new FormData(form);
    const rates = {
      input: Number(values.get("input")),
      cached: Number(values.get("cached")),
      output: Number(values.get("output")),
    };
    setBusy(true);
    show("");
    try {
      await api().TraceSetPrice(scope, name.provider, name.model, rates);
      setRows([...rows.filter((r) => r !== current), { ...name, ...rates }]);
      show("已保存");
    } catch {
      show("保存失败，请检查名称和单价后重试。");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        void save(e.currentTarget);
      }}
      onChange={() => show("")}
    >
      {!demo && rows.length > 0 && (
        <select
          aria-label="已配置的模型"
          value={current ? rows.indexOf(current) : ""}
          disabled={busy}
          onChange={(e) => {
            const row = rows[Number(e.target.value)];
            setName(
              e.target.value === ""
                ? { provider: "openai", model: "" }
                : { provider: row.provider, model: row.model },
            );
          }}
        >
          <option value="">新增模型</option>
          {rows.map((row, i) => (
            <option key={i} value={i}>
              {row.provider} / {row.model}
            </option>
          ))}
        </select>
      )}
      <div className="traceSetupFields">
        {(["provider", "model"] as const).map((key) => (
          <label key={key}>
            {key === "provider" ? "提供商" : "模型"}
            <input
              value={name[key]}
              required
              readOnly={demo}
              disabled={busy}
              spellCheck={false}
              onChange={(e) => setName({ ...name, [key]: e.target.value })}
            />
          </label>
        ))}
        {(Object.keys(amounts) as Array<keyof typeof amounts>).map((key) => (
          <label key={key + JSON.stringify(current)}>
            {amounts[key]}
            <input
              name={key}
              type="number"
              min="0"
              max="1000000"
              required
              step="any"
              disabled={busy}
              defaultValue={price?.[key]}
            />
          </label>
        ))}
      </div>
      <div className="row">
        <button
          type="submit"
          disabled={busy || !validID(name.provider) || !name.model.trim()}
        >
          {current ? "更新单价" : "保存单价"}
        </button>
        {!validID(name.provider) && (
          <span role="alert">提供商名称请遵循应用名的格式。</span>
        )}
        {status && (
          <span role="status" className={status === "已保存" ? "ok" : "error"}>
            {status}
          </span>
        )}
      </div>
    </form>
  );
}

function Install({
  app,
  environment,
  copied,
}: TraceScope & { copied: boolean }) {
  return (
    <section>
      <h2>4　安装并验证 SDK</h2>
      <p>
        先在 SeikoGW
        源码根目录打包，再到应用目录安装。将路径替换为本机生成的包路径。
      </p>
      <pre>(cd packages/trace-sdk &amp;&amp; npm ci &amp;&amp; npm pack)</pre>
      <pre>npm install /绝对路径/seiko-trace-0.1.0.tgz</pre>
      <p>
        在应用目录把以下代码保存为 check.mjs。这次验证只记录一个本地工具调用。
      </p>
      <pre>{`import { createTracer } from "@seiko/trace";

const tracer = createTracer({
  app: "${app}",
  environment: "${environment}"
});
try {
  await tracer.trace("check", async run => {
    const ok = await tracer.tool("ping", () => true);
    run.setStatus(ok ? "ok" : "error");
  });
} finally {
  console.log(await tracer.flush());
}`}</pre>
      <p>在设置令牌的同一终端运行。看到 sent 为 1 后，回到主页面刷新。</p>
      <pre>
        {copied
          ? 'SEIKO_TRACE_TOKEN="$seiko_token" node check.mjs'
          : "node check.mjs"}
      </pre>
      <p>
        实际运行时，通过 SEIKO_TRACE_TOKEN 传入令牌。将模型调用放进 trace
        回调，在 OpenAI 客户端构造参数中传入 fetch:
        tracer.openaiFetch()。步骤名只用固定标签，避免包含正文、密钥和路径。
      </p>
    </section>
  );
}
