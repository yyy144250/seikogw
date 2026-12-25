import {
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

export function sidebarGroups(pinned: readonly number[] = []): typeof groups {
  return groups.map(([name, ids]) => [
    name,
    ids.filter(
      (id) => id !== p.gateway && (!isOptional(id) || pinned.includes(id)),
    ),
  ]);
}
