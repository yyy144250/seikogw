import { History, type Call } from "./history";
import { Routes, type Rule } from "./routes";
import { useState, useEffect, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import {
  LayoutDashboard,
  Boxes,
  Server,
  Layers,
  KeyRound,
  Activity,
  ArrowRight,
  Plus,
  RefreshCw,
  ChevronRight,
  SquareTerminal,
  Copy,
  Play,
  Square,
  Check,
  Pencil,
  X,
  Search,
  ShieldCheck,
  Cable,
  CircleHelp,
  Unplug,
  Globe,
  Cpu,
  ArrowDownLeft,
  ArrowUpRight,
  Clock3,
  RotateCw,
} from "lucide-react";
import openai from "@lobehub/icons-static-svg/icons/openai.svg";
import ds from "@lobehub/icons-static-svg/icons/deepseek-color.svg";
import qwen from "@lobehub/icons-static-svg/icons/qwen-color.svg";
import silicon from "@lobehub/icons-static-svg/icons/siliconcloud-color.svg";
import moon from "@lobehub/icons-static-svg/icons/moonshot.svg";
import ollama from "@lobehub/icons-static-svg/icons/ollama.svg";
import "./style.css";

type Provider = {
  ID: number;
  Name: string;
  URL: string;
  Enabled: boolean;
  Keys: { ID: number; Name: string; Source: string; Enabled: boolean }[];
};
type State = {
  Task: {
    ID: string;
    Name: string;
    Used: number;
    Spent: number;
    Limit: number;
    USD: number;
    Uncertain: boolean;
  };
  Clients: Record<string, { Command: string; Model: string }>;
  Routes: Rule[];
  Providers: Provider[];
  Running: boolean;
  Active: number;
  Address: string;
  Route: number;
  Model: string;
  Usage: Record<string, number>;
};
type Action = Promise<void>;
declare global {
  interface Window {
    runtime: { ClipboardSetText(text: string): Promise<void> };
    go: {
      main: {
        Desktop: {
          State(): Promise<State>;
          Task(name: string, limit: number, usd: number): Action;
          History(): Promise<Call[]>;
          Project(id: string, unlink: boolean): Action;
          Login(setting: number): Promise<number>;
          Connect(client: string, model: string): Promise<string>;
          Disconnect(client: string): Action;
          SaveRoute(rule: Rule): Action;
          DeleteRoute(id: number): Action;
          Edit(id: number, name: string, url: string): Action;
          Remove(id: number, key: number): Action;
          Add(name: string, url: string): Action;
          Rename(id: number, name: string): Action;
          Toggle(id: number, key: number, on: boolean): Action;
          AddKey(id: number, name: string, value: string, env: boolean): Action;
          Models(id: number): Promise<string[] | null>;
          Reload(): Action;
          Start(id: number, model: string, port: number): Action;
          Stop(): Action;
          AccessKey(): Promise<string>;
        };
      };
    };
  }
}
const api = () => window.go.main.Desktop;
const presets = [
  ["OpenAI", "https://api.openai.com/v1", openai],
  ["DeepSeek", "https://api.deepseek.com/v1", ds],
  ["硅基流动", "https://api.siliconflow.cn/v1", silicon],
  ["通义千问", "https://dashscope.aliyuncs.com/compatible-mode/v1", qwen],
  ["Moonshot", "https://api.moonshot.cn/v1", moon],
  ["Ollama", "http://127.0.0.1:11434/v1", ollama],
];
const pages = [
  "概览",
  "供应商",
  "模型库",
  "本地网关",
  "任务与用量",
  "客户端接入",
];
const icons = [LayoutDashboard, Boxes, Layers, Server, Activity, CircleHelp];
function logo(url: string) {
  const found = presets.find(
    (p) => new URL(p[1]).hostname === new URL(url).hostname,
  );
  return found ? <img src={found[2]} /> : <Globe />;
}
function Switch({
  on,
  toggle,
  label,
}: {
  on: boolean;
  toggle: () => void;
  label: string;
}) {
  return (
    <button aria-label={label} role="switch" aria-checked={on} onClick={toggle}>
      <i />
    </button>
  );
}

function App() {
  const [login, setLogin] = useState(-1);
  const [agentModel, pickModel] = useState("");
  const [page, go] = useState(0),
    [state, set] = useState<State>(),
    [error, fail] = useState(""),
    [busy, wait] = useState(false);
  const [modal, show] = useState(""),
    [name, setName] = useState(""),
    [value, change] = useState(""),
    [env, setEnv] = useState(false);
  const [id, select] = useState(0),
    [models, load] = useState<string[]>(),
    [query, search] = useState(""),
    [port, listen] = useState("8080"),
    [model, route] = useState("");
  const [toast, say] = useState("");
  const rows = state?.Providers ?? [],
    current = rows.find((p) => p.ID === id),
    running = state?.Running,
    usage = state?.Usage ?? {};
  const selected = rows.find((p) => p.ID === state?.Route);
  const base = "http://" + (state?.Address || "127.0.0.1:" + port) + "/v1";
  // 从 Go 获取清单和汇总，不在前端保存厂商密钥。
  async function sync() {
    set(await api().State());
  }
  useEffect(() => {
    api()
      .Login(-1)
      .then(setLogin)
      .catch(() => setLogin(-1));
    sync().catch((e) => fail(String(e)));
  }, []);
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => sync().catch((e) => fail(String(e))), 4000);
    return () => clearInterval(t);
  }, [running]);
  useEffect(() => {
    if (toast) {
      const t = setTimeout(() => say(""), 2400);
      return () => clearTimeout(t);
    }
  }, [toast]);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) close();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [busy]);
  // 写入成功后重新读取；即使换池失败，数据库中的开关也可能已经更新。
  async function run(fn: () => Promise<unknown>, message = "") {
    if (busy) return;
    wait(true);
    fail("");
    try {
      await fn();
      await sync();
      say(message);
    } catch (e) {
      fail(
        String(e).replace(
          /.*UNIQUE constraint failed.*/,
          "名称或凭证已存在，请检查后重试",
        ),
      );
      await sync().catch(() => {});
    } finally {
      wait(false);
    }
  }
  function close() {
    show("");
    change("");
    fail("");
  }
  function choose(i: number) {
    if (i !== id) route("");
    select(i);
    load(undefined);
    search("");
  }
  function nav(i: number) {
    go(i);
    fail("");
    if (!current && rows.length) choose(rows[0].ID);
  }
  function popup(kind: string, n = "", v = "") {
    setName(n);
    change(v);
    setEnv(false);
    show(kind);
    fail("");
  }
  function add(n = "", url = "") {
    popup("添加供应商", n, url);
  }
  function save(e: FormEvent) {
    e.preventDefault();
    run(async () => {
      if (modal === "移除密钥" || modal === "删除供应商") {
        await api().Remove(id, Number(value));
        choose(0);
      } else if (modal === "添加供应商") {
        await api().Add(name, value);
        const res = await api().State();
        choose(res.Providers.find((p) => p.Name === name.trim())!.ID);
        go(1);
      } else if (modal === "编辑供应商") await api().Edit(id, name, value);
      else await api().AddKey(id, name, value, env);
      close();
    }, "已保存");
  }
  function copy(text: string) {
    return window.runtime.ClipboardSetText(text);
  }
  const picker = (
    <select
      aria-label="供应商"
      disabled={busy}
      value={id}
      onChange={(e) => choose(Number(e.target.value))}
    >
      <option disabled value={0}>
        选择供应商
      </option>
      {rows.map((p) => (
        <option key={p.ID} value={p.ID}>
          {p.Name}
          {p.Enabled ? "" : "（已停用）"}
        </option>
      ))}
    </select>
  );
  const status = running ? (state.Active ? "运行中" : "转发暂停") : "未启动";
  const primary = (
    <button className="primary" onClick={() => add()}>
      <Plus />
      添加供应商
    </button>
  );
  const list = (
    <div className="stack">
      {rows.map((p) => (
        <article key={p.ID}>
          <div className="row">
            <button
              className="bare grow"
              onClick={() => choose(current === p ? 0 : p.ID)}
            >
              {logo(p.URL)}
              <div className="grow">
                <b>{p.Name}</b>
                <small>
                  #{p.ID} · {p.URL}
                </small>
              </div>
              {p.Keys.length} 把密钥
              <ChevronRight className={current === p ? "down" : ""} />
            </button>
            <Switch
              label={"启停 " + p.Name}
              on={p.Enabled}
              toggle={() =>
                run(() => api().Toggle(p.ID, 0, !p.Enabled), "已更新供应商状态")
              }
            />
          </div>
          {current === p && (
            <div className="detail">
              {p.Keys.map((k) => (
                <div className="row key" key={k.ID}>
                  <KeyRound />
                  <button
                    onClick={() => popup("移除密钥", k.Name, String(k.ID))}
                  >
                    移除
                  </button>
                  <span className="grow">
                    #{k.ID}　{k.Name}
                  </span>
                  <small>
                    {k.Source === "env" ? "环境变量" : "系统钥匙串"}
                  </small>
                  <Switch
                    label={"启停 " + k.Name}
                    on={k.Enabled}
                    toggle={() =>
                      run(
                        () => api().Toggle(p.ID, k.ID, !k.Enabled),
                        "已更新密钥状态",
                      )
                    }
                  />
                </div>
              ))}
              {!p.Keys.length && <p>还没有密钥。仅本地免密服务可直接使用。</p>}
              <div className="row">
                <button onClick={() => popup("添加密钥")}>
                  <Plus />
                  添加密钥
                </button>
                <button onClick={() => popup("编辑供应商", p.Name, p.URL)}>
                  <Pencil />
                  编辑
                </button>
                <div className="grow" />
                <button
                  disabled={busy || !p.Enabled}
                  onClick={() =>
                    run(async () => {
                      const result = await api().Models(p.ID);
                      say("连接正常 · " + (result?.length || 0) + " 个模型");
                    })
                  }
                >
                  测试连接
                </button>
                <button onClick={() => popup("删除供应商", p.Name, "0")}>
                  删除
                </button>
                <button onClick={() => nav(2)}>
                  查看模型
                  <ArrowRight />
                </button>
              </div>
            </div>
          )}
        </article>
      ))}
    </div>
  );
  const quick = (
    <>
      <div className="section">
        <h2>快速添加供应商</h2>
        <button className="link" onClick={() => add()}>
          <Plus />
          自定义接入
        </button>
      </div>
      <div className="cards">
        {presets.map(([n, url, img]) => (
          <button key={n} onClick={() => add(n, url)}>
            <img src={img} />
            <div className="grow">
              <b>{n}</b>
              <small>{new URL(url).host}</small>
            </div>
            <Plus />
          </button>
        ))}
      </div>
    </>
  );
  const empty = (
    <article>
      <p>先添加一家供应商，再选择模型和启动网关。</p>
      {primary}
    </article>
  );
  const metrics = (items: [typeof Boxes, string, number | string][]) => (
    <div className="metrics">
      {items.map(([Icon, label, v]) => (
        <article key={label}>
          <i>
            <Icon />
          </i>
          <div>
            <small>{label}</small>
            <strong>{v.toLocaleString()}</strong>
          </div>
        </article>
      ))}
    </div>
  );
  const message = error && <div className="error">{error}</div>;
  return (
    <div className="shell">
      <aside>
        <div className="brand">
          <span>
            <Layers />
          </span>
          SeikoGW
        </div>
        {pages.map((n, i) => {
          const Icon = icons[i];
          return (
            <div className={i === 5 ? "bottom" : ""} key={n}>
              {i === 1 && <label>配置</label>}
              {i === 4 && <label>监控</label>}
              <button
                className={page === i ? "selected" : ""}
                onClick={() => nav(i)}
              >
                <Icon />
                {n}
              </button>
            </div>
          );
        })}
        <button className="status" onClick={() => nav(3)}>
          <em className={running && state.Active ? "green" : ""} />
          <div>
            网关{status}
            <small>{state?.Address || "127.0.0.1:" + port}</small>
          </div>
        </button>
      </aside>
      <main>
        <header>
          <span>个人空间</span>
          <ChevronRight />
          {pages[page]}
          <div className="grow" />
          <button
            title="从 SQLite 重新加载；运行中将刷新上游池"
            disabled={busy}
            onClick={() => run(() => api().Reload(), "配置已刷新")}
          >
            <RefreshCw className={busy ? "spin" : ""} />
          </button>
        </header>
        <section>
          <div className="body">
            {!modal && message}
            {page === 0 ? (
              <>
                <div className="hero">
                  <div className="eyebrow">
                    <span />
                    SEIKOGW　/　LOCAL
                  </div>
                  <h1>个人 AI 网关</h1>
                  <p>在本机管理模型、密钥与调用用量。</p>
                  {rows.length ? (
                    <button className="primary" onClick={() => nav(3)}>
                      <Server />
                      管理网关
                    </button>
                  ) : (
                    primary
                  )}
                </div>
                {metrics([
                  [Boxes, "已启用供应商", rows.filter((p) => p.Enabled).length],
                  [
                    KeyRound,
                    "已配置密钥",
                    rows.reduce((n, p) => n + p.Keys.length, 0),
                  ],
                  [Activity, "本次请求", usage.Requests ?? 0],
                ])}
                {rows.length ? (
                  <>
                    <div className="section">
                      <h2>我的供应商</h2>
                      <button className="link" onClick={() => nav(1)}>
                        管理全部
                        <ArrowRight />
                      </button>
                    </div>
                    {list}
                  </>
                ) : (
                  quick
                )}
                <footer>
                  <ShieldCheck />
                  配置保存在本机，支持 macOS 钥匙串
                </footer>
              </>
            ) : (
              <>
                <div className="section title">
                  <h1>{pages[page]}</h1>
                  {page === 1 && primary}
                </div>
                {page === 5 && (
                  <article>
                    <h2>独立启动器</h2>
                    <p>
                      Codex 需要原生 Responses。Claude Code 通过 Messages 转
                      Chat，支持文本和部分工具，暂不支持图片和扩展思考。
                    </p>
                    <p>
                      先启动本地网关。选择模型后生成仅本次网关有效的启动命令，在项目终端粘贴运行。原客户端配置保持不变。断开只影响新启动，已运行的会话请自行退出。
                    </p>
                    <input
                      style={{ width: "100%" }}
                      placeholder="模型 ID 或已保存的路由别名"
                      value={state?.Model && running ? state.Model : agentModel}
                      disabled={!!(state?.Model && running)}
                      onChange={(e) => pickModel(e.target.value)}
                    />
                    {["codex", "claude"].map((client) => {
                      const l = state?.Clients?.[client];
                      return (
                        <div className="row key" key={client}>
                          <b>{client === "codex" ? "Codex" : "Claude Code"}</b>
                          <small className="grow">{l?.Model || "未接入"}</small>
                          {l ? (
                            <>
                              <button
                                onClick={() =>
                                  run(
                                    () => copy(l.Command),
                                    "已复制，粘贴到项目终端运行",
                                  )
                                }
                              >
                                复制启动命令
                              </button>
                              <button
                                onClick={() =>
                                  run(
                                    () => api().Disconnect(client),
                                    "已解除接入",
                                  )
                                }
                              >
                                断开并还原
                              </button>
                            </>
                          ) : (
                            <button
                              disabled={!running}
                              onClick={() =>
                                run(
                                  () =>
                                    api().Connect(
                                      client,
                                      state?.Model || agentModel,
                                    ),
                                  "已生成独立启动器",
                                )
                              }
                            >
                              接入
                            </button>
                          )}
                        </div>
                      );
                    })}
                  </article>
                )}
                {page === 1 ? (
                  <>
                    <p>和命令行共用同一份配置。展开供应商即可管理密钥。</p>
                    {rows.length ? list : quick}
                  </>
                ) : page === 2 ? (
                  rows.length ? (
                    <>
                      <article>
                        <div className="row">
                          {picker}
                          <button
                            className="primary"
                            disabled={!current?.Enabled || busy}
                            onClick={() =>
                              run(async () =>
                                load((await api().Models(id)) ?? []),
                              )
                            }
                          >
                            <RefreshCw />
                            获取模型
                          </button>
                        </div>
                        <p>
                          通过第一把启用的密钥查询
                          /v1/models，模型列表仅在本次查看时使用。
                        </p>
                      </article>
                      {models && (
                        <article>
                          <div className="row">
                            <Search />
                            <input
                              placeholder="搜索模型 ID"
                              value={query}
                              onChange={(e) => search(e.target.value)}
                            />
                          </div>
                          {models
                            .filter((m) =>
                              m.toLowerCase().includes(query.toLowerCase()),
                            )
                            .map((m) => (
                              <div className="row key" key={m}>
                                <Cpu />
                                <span className="grow">{m}</span>
                                <button
                                  disabled={running}
                                  onClick={() => {
                                    route(m);
                                    go(3);
                                  }}
                                >
                                  用于网关
                                </button>
                              </div>
                            ))}
                          {!models.length && <p>供应商返回了空列表。</p>}
                        </article>
                      )}
                    </>
                  ) : (
                    empty
                  )
                ) : page === 3 ? (
                  <>
                    <article>
                      <h2>桌面网关 · {status}</h2>
                      {running ? (
                        <>
                          <p>
                            {state.Route === -1
                              ? "别名路由"
                              : selected?.Name || "已移除"}
                            　/　
                            {state.Model || "全部模型"}　/　{state.Active}{" "}
                            个可用上游
                          </p>
                          <div className="row">
                            <code className="grow">{base}</code>
                            <button
                              onClick={() =>
                                run(() => copy(base), "地址已复制")
                              }
                            >
                              <Copy />
                              复制地址
                            </button>
                            <button
                              onClick={() =>
                                run(
                                  async () => copy(await api().AccessKey()),
                                  "本次网关密钥已复制",
                                )
                              }
                            >
                              <KeyRound />
                              复制访问密钥
                            </button>
                          </div>
                          <p>
                            密钥随每次启动更新。停止网关或退出应用将断开正在进行的请求。
                          </p>
                          <button
                            onClick={() =>
                              run(() => api().Stop(), "网关已停止")
                            }
                          >
                            <Square />
                            停止网关
                          </button>
                        </>
                      ) : rows.length ? (
                        <>
                          <p>
                            仅监听
                            127.0.0.1。选择一家供应商，启用的密钥会参与轮询。
                          </p>
                          <div className="fields">
                            供应商{picker}模型 ID
                            <input
                              value={model}
                              onChange={(e) => route(e.target.value)}
                              placeholder="留空允许所有模型，按原名转发"
                            />
                            本机端口
                            <input
                              type="number"
                              value={port}
                              onChange={(e) => listen(e.target.value)}
                            />
                          </div>
                          <button
                            className="primary"
                            disabled={!current?.Enabled || busy}
                            onClick={() =>
                              run(
                                () => api().Start(id, model, Number(port)),
                                "网关已启动",
                              )
                            }
                          >
                            <Play />
                            启动网关
                          </button>
                        </>
                      ) : (
                        empty
                      )}
                    </article>
                    <Routes
                      rules={state?.Routes ?? []}
                      providers={rows}
                      running={!!running}
                      model={model}
                      id={id}
                      port={Number(port)}
                      run={run}
                    />
                    <article>
                      <h2>后台运行</h2>
                      <p>
                        关闭窗口后仍运行。点击菜单栏 Seiko
                        可重新打开或退出。登录时仅启动应用，不自动监听端口。
                      </p>
                      <div className="row">
                        <span className="grow">
                          登录时打开 SeikoGW{" "}
                          {login === 2
                            ? "· 需在系统设置批准"
                            : login < 0
                              ? "· 不可用"
                              : ""}
                        </span>
                        {login >= 0 && (
                          <Switch
                            on={login === 1}
                            label="登录时打开"
                            toggle={() =>
                              run(async () =>
                                setLogin(
                                  await api().Login(login === 1 ? 0 : 1),
                                ),
                              )
                            }
                          />
                        )}
                      </div>
                    </article>
                    <article>
                      <h2>客户端配置</h2>
                      <p>
                        将客户端的 Base URL 和 API Key 指向本地网关。已运行的
                        CLI 网关属于独立进程，请选择不同端口。
                      </p>
                      <button onClick={() => nav(5)}>
                        查看客户端接入
                        <ArrowRight />
                      </button>
                    </article>
                  </>
                ) : page === 4 ? (
                  <>
                    <History
                      active={state?.Task.Name || ""}
                      task={state?.Task}
                      running={!!running}
                      run={run}
                    />
                    <p>
                      桌面网关本次启动以来的汇总。重启后清零，不保存对话正文。
                    </p>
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
                              (100 * usage.Input) /
                                (usage.Input + usage.Output || 1) +
                              "%",
                          }}
                        />
                        <i style={{ flex: usage.Output ? 1 : 0 }} />
                      </div>
                      <p>蓝色为输入，青色为输出。仅汇总上游已报告的用量。</p>
                    </article>
                  </>
                ) : (
                  <>
                    <article>
                      <h2>将客户端接入 SeikoGW</h2>
                      <p>
                        1　添加供应商，在展开的卡片中保存密钥。Ollama
                        等免密服务可跳过密钥。
                      </p>
                      <p>
                        2　在模型库中获取模型，再选择用于网关。也可以直接到本地网关填写模型
                        ID。
                      </p>
                      <p>
                        3　启动网关，复制地址和本次访问密钥，填入支持自定义地址的客户端。Codex
                        需要上游支持 Responses。
                      </p>
                      <button onClick={() => nav(3)}>
                        <Cable />
                        前往本地网关
                      </button>
                    </article>
                    <article>
                      <h2>
                        <SquareTerminal /> 对照命令行
                      </h2>
                      <p>
                        在项目根目录执行以下命令，查看第 17～19
                        课使用的同一份数据。把 1 换成实际供应商编号。
                      </p>
                      <pre>
                        {
                          "go run ./cmd/seikogw provider list\ngo run ./cmd/seikogw key list 1\ngo run ./cmd/seikogw models 1"
                        }
                      </pre>
                      <p>
                        从 CLI 修改配置后，点击右上角刷新。若独立 CLI
                        网关也在运行，仍需单独向它发送 SIGHUP。
                      </p>
                    </article>
                  </>
                )}
              </>
            )}
          </div>
        </section>
      </main>
      {modal && (
        <div
          className="shade"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget && !busy) close();
          }}
        >
          <form onSubmit={save}>
            <div className="section">
              <h2>{modal}</h2>
              <button type="button" disabled={busy} onClick={close}>
                <X />
              </button>
            </div>
            {message}
            {modal === "移除密钥" || modal === "删除供应商" ? (
              <p>
                确认{modal}「{name}
                」？此操作无法撤销。钥匙串凭证也会清理，最后一把密钥移除时将停用供应商。
              </p>
            ) : (
              <>
                <label>
                  {modal === "添加密钥" ? "密钥备注" : "供应商名称"}
                  <input
                    required
                    autoFocus
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder={
                      modal === "添加密钥" ? "例如 work" : "例如 DeepSeek"
                    }
                  />
                </label>
                {modal !== "添加密钥" && (
                  <label>
                    API 地址
                    <input
                      required
                      type="url"
                      placeholder="https://example.com/v1"
                      value={value}
                      onChange={(e) => change(e.target.value)}
                    />
                    <small>
                      保存后可继续添加密钥。请确认地址属于可信供应商。
                    </small>
                  </label>
                )}
                {modal === "添加密钥" && (
                  <>
                    <label>
                      保存方式
                      <select
                        value={env ? "env" : "vault"}
                        onChange={(e) => {
                          setEnv(e.target.value === "env");
                          change("");
                        }}
                      >
                        <option value="vault">macOS 钥匙串</option>
                        <option value="env">环境变量引用</option>
                      </select>
                    </label>
                    <label>
                      {env ? "变量名" : "API Key"}
                      <input
                        autoComplete="off"
                        type={env ? "text" : "password"}
                        placeholder={
                          env ? "SEIKOGW_PROVIDER_WORK" : "输入厂商密钥"
                        }
                        required
                        value={value}
                        onChange={(e) => change(e.target.value)}
                      />
                      <small>
                        {env
                          ? "从 Finder 启动时通常无法读取终端 export 的变量。"
                          : "凭证绑定到 " + current?.URL}
                      </small>
                    </label>
                  </>
                )}
              </>
            )}
            <div className="row end">
              <button type="button" disabled={busy} onClick={close}>
                取消
              </button>
              <button className="primary" disabled={busy}>
                {modal === "删除供应商" || modal === "移除密钥"
                  ? "确认删除"
                  : "保存"}
              </button>
            </div>
          </form>
        </div>
      )}
      {toast && (
        <div className="toast">
          <Check />
          {toast}
        </div>
      )}
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
