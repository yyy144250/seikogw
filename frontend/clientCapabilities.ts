export type LauncherSpec = { ID: string; Name: string; Protocol: string };
export function available(launchers: LauncherSpec[], protocols: string[]) {
  return launchers.filter((c) => protocols.includes(c.Protocol));
}
