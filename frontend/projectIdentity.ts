import type { Call } from "./history";

// Old basename-only links can be inspected but must not merge unrelated projects.
export function projectKey(row: Call) {
  return row.ProjectID ? row.Project : "";
}
export function projectSource(row: Call) {
  if (row.ProjectSource === "session") return "会话历史关联";
  if (row.ProjectSource === "legacy")
    return "旧任务关联 · 只有目录名，请重新关联";
  if (row.ProjectSource === "launcher") return "专属项目终端";
  if (row.ProjectSource === "task") return "手动关联任务";
  return "未归属";
}
export function projectLink(row: Call) {
  if (row.ProjectSource === "launcher" && row.LauncherRevision)
    return "launcher:" + row.LauncherRevision;
  if (row.ProjectSource === "task" || row.ProjectSource === "legacy")
    return row.Task?.ID;
}
