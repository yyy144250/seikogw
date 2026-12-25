// Native menus send only a fixed action, never selectors or executable code.
export function trayDestination(action: string, pages: Record<string, number>) {
  switch (action) {
    case "live":
      return pages.home;
    case "environment":
      return pages.diagnostics;
    case "sessions":
      return pages.sessions;
    default:
      return undefined;
  }
}
