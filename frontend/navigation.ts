import {
  Puzzle,
  Sparkles,
  FolderKanban,
  MessagesSquare,
  Stethoscope,
  LayoutDashboard,
  Activity,
  Boxes,
  FlaskConical,
  GitBranch,
  HeartPulse,
  Layers,
  ListChecks,
  Monitor,
  Network,
  Server,
  Settings,
  Users,
  type LucideIcon,
} from "lucide-react";
// Keep legacy indices for existing cross-page links. Display order lives in groups.
export const Page = {
  routes: 0,
  providers: 1,
  models: 2,
  gateway: 3,
  usage: 4,
  clients: 5,
  accounts: 6,
  settings: 7,
  tasks: 8,
  devices: 9,
  health: 10,
  bench: 11,
  home: 12,
  diagnostics: 13,
  projects: 14,
  sessions: 15,
} as const;
const p = Page;
export const pages: Record<number, [string, LucideIcon]> = {
  [p.diagnostics]: ["请求诊断", Stethoscope],
  [p.projects]: ["项目分析", FolderKanban],
  [p.sessions]: ["会话", MessagesSquare],
  [p.home]: ["概览", LayoutDashboard],
  [p.clients]: ["客户端接入", Monitor],
  [p.tasks]: ["任务中心", ListChecks],
  [p.bench]: ["工程评测", FlaskConical],
  [p.providers]: ["供应商", Boxes],
  [p.accounts]: ["账号与额度", Users],
  [p.models]: ["模型库", Layers],
  [p.routes]: ["路由", GitBranch],
  [p.gateway]: ["网关", Server],
  [p.devices]: ["设备共享", Network],
  [p.usage]: ["用量分析", Activity],
  [p.health]: ["供应商健康", HeartPulse],
  [p.settings]: ["设置", Settings],
};
export const groups: [string, number[]][] = [
  ["工作台", [p.home, p.clients, p.sessions]],
  ["项目", [p.projects, p.tasks, p.bench]],
  ["资源", [p.providers, p.accounts, p.models, p.routes, p.gateway, p.devices]],
  ["记录", [p.usage, p.diagnostics, p.health]],
];

export function pageGroup(page: number) {
  return groups.find(([, ids]) => ids.includes(page))?.[0] ?? "系统";
}

// Extra pages keep their route identity and original group, including when
// opened via a tray action, a deep link or a shortcut from another page.
export const optionalPages = [
  p.bench,
  p.accounts,
  p.routes,
  p.devices,
  p.health,
] as const;
export const related: Partial<Record<number, number[]>> = {
  [p.providers]: [p.accounts, p.health],
  [p.models]: [p.routes],
  [p.gateway]: [p.devices],
  [p.projects]: [p.bench],
};

export function isOptional(id: number) {
  return optionalPages.some((page) => page === id);
}

export function sidebarGroups(pinned: readonly Pin[] = []): typeof groups {
  return groups.map(([name, ids]) => [
    name,
    ids.filter(
      (id) => id !== p.gateway && (!isOptional(id) || pinned.includes(id)),
    ),
  ]);
}

export type ExtensionEntry = {
  id: string;
  title: string;
  owner: string;
  kind: "page" | "command";
  run: () => void;
};
export type ExtensionActions = {
  extensions?: readonly ExtensionEntry[];
  manageExtensions?: () => void;
};
export const requestView = { "usage.source": "桌面网关", "usage.tab": "请求" } as const;
// A shortcut only selects a local report. Preserve the user's filters unless
// the shortcut explicitly names a time range. No arbitrary extension payloads.
const reports = [
  ["weekly", "项目周报", "上周 周报 洞察 weekly", p.projects, { projectTab: "项目周报", weeklyOffset: 0 }],
  ["health", "项目健康", "健康分析 变化", p.projects, { projectTab: "健康分析" }],
  ["compare", "配置对比", "配置比较 推理档位 配置变化", p.projects, { projectTab: "配置对比" }],
  ["cost", "费用变化", "开销 成本 费用对比", p.projects, { projectTab: "费用变化" }],
  ["traces", "AI 应用", "AI应用 Agent Trace SDK 运行追踪 成本 步骤", p.usage, { "usage.source": "AI 应用" }],
  ["purpose", "请求用途", "后台请求 请求来源", p.usage, { "usage.source": "请求用途" }],
  ["requests", "请求记录", "日志 请求 ID HTTP", p.usage, requestView],
  ["context", "上下文分析", "缓存 输入 token", p.usage, { "usage.source": "桌面网关", "usage.tab": "上下文" }],
] as const;

export type CommandActions = ExtensionActions & {
  openAnalysis?: () => void;
  openReport?: (page: number, fields: typeof reports[number][4]) => void;
};

// Keep installed extension identities disjoint from the numeric desktop routes.
// Preferences are display hints only; rendering always checks active contributions.
export type Pin = number | string;
export function readPins(raw: string | null): Pin[] {
  try {
    const value: unknown = JSON.parse(raw || "[]");
    if (Array.isArray(value)) {
      return [
        ...new Set<Pin>(
          value.filter((i) =>
            typeof i === "string"
              ? !!i.trim() && i.length <= 512
              : typeof i === "number" && isOptional(i),
          ),
        ),
      ];
    }
  } catch {
    /* A broken preference must not block startup. */
  }
  return [];
}

export function extensionPages(
  entries: readonly ExtensionEntry[],
  pins?: readonly Pin[],
) {
  return entries.filter(
    (entry) => entry.kind === "page" && (!pins || pins.includes(entry.id)),
  );
}

const aliases: Record<number, string> = {
  [p.clients]: "clients agents 接入",
  [p.tasks]: "tasks 任务",
  [p.providers]: "providers 来源",
  [p.models]: "models 模型",
  [p.gateway]: "gateway 服务",
  [p.routes]: "routes routing 路由组",
  [p.devices]: "devices share 共享",
  [p.diagnostics]: "diagnostics errors 故障",
  [p.accounts]: "accounts quota 额度",
  [p.usage]: "usage cost 费用 统计",
  [p.bench]: "bench benchmark 评测",
  [p.home]: "home overview 首页",
  [p.health]: "health 线路 质量抽查",
  [p.settings]: "settings 偏好",
  [p.projects]: "projects",
  [p.sessions]: "sessions 会话",
};
export type Command = {
  id: string;
  title: string;
  hint: string;
  keywords: string;
  icon: LucideIcon;
  run: () => void;
};

// Register navigation, never raw Desktop method names. Extension handlers
// are host callbacks and must apply the same checks as opening via the UI.
export function commands(
  nav: (page: number) => void,
  { extensions = [], manageExtensions, openAnalysis, openReport }: CommandActions = {},
) {
  const builtin = [
    ...groups,
    ["系统", [Page.settings]] as [string, number[]],
  ].flatMap(([hint, ids]) =>
    ids.map((id) => ({
      id: "page:" + id,
      title: pages[id][0],
      hint,
      keywords: aliases[id],
      icon: pages[id][1],
      run: () => nav(id),
    })),
  );
  if (openReport)
    for (const [id, title, keywords, page, fields] of reports) {
      builtin.push({
        id: "report:" + id,
        title, keywords,
        hint: pages[page][0] + (id === "weekly" ? " · 上周" : ""),
        icon: pages[page][1],
        run: () => openReport(page, fields),
      });
    }
  if (openAnalysis)
    builtin.push({
      id: "analysis",
      title: "AI 分析",
      hint: "复制给 Agent 或用我的模型分析",
      keywords: "请求 会话 消耗 线路 变化 数据 摘要 API 脱敏 JSON Codex",
      icon: Sparkles,
      run: openAnalysis,
    });
  if (manageExtensions)
    builtin.push({
      id: "manage",
      title: "管理扩展",
      hint: "设置",
      keywords: "extensions plugins 插件",
      icon: Puzzle,
      run: manageExtensions,
    });
  return [
    ...builtin,
    ...extensions.map((x) => ({
      id: "ext:" + x.id,
      title: x.title,
      hint: "扩展 · " + x.owner,
      keywords: "extensions plugins 插件",
      icon: Puzzle,
      run: x.run,
    })),
  ] satisfies Command[];
}

export function findCommands(all: Command[], term: string, recent: unknown) {
  const words = term.trim().toLowerCase().split(/\s+/);
  const rank = (c: Command) => {
    if (c.id.startsWith("report:") && c.title === term.trim()) return -1;
    const i = Array.isArray(recent) ? recent.indexOf(c.id) : -1;
    return i < 0 ? Infinity : i;
  };
  return all
    .filter((c) => {
      const text = (c.title + " " + c.keywords + " " + c.hint).toLowerCase();
      return words.every((word) => text.includes(word));
    })
    .sort((a, b) => rank(a) - rank(b));
}

export function paletteShortcut(
  e: Pick<
    KeyboardEvent,
    | "key"
    | "metaKey"
    | "ctrlKey"
    | "shiftKey"
    | "altKey"
    | "isComposing"
    | "repeat"
    | "defaultPrevented"
  >,
  blocked: boolean,
) {
  return (
    !blocked &&
    e.metaKey &&
    !e.ctrlKey &&
    !e.shiftKey &&
    !e.altKey &&
    !e.repeat &&
    !e.defaultPrevented &&
    !e.isComposing &&
    e.key.toLowerCase() === "k"
  );
}
