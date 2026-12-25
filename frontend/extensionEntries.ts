import type { Extension } from "./ExtensionCenter";
import type { ExtensionEntry } from "./navigation";

export function extensionEntries(
  list: Extension[] | undefined,
  open: (id: string, page: string) => void,
): ExtensionEntry[] {
  return (list || [])
    .filter((item) => item.state === "active")
    .flatMap((item) => {
      const pages = item.contributes.pages || [];
      function entry(
        kind: ExtensionEntry["kind"],
        id: string,
        title: string,
        page: string,
      ): ExtensionEntry {
        return {
          id: [item.id, kind, id].join(":"),
          title,
          owner: item.name,
          kind,
          run: () => open(item.id, page),
        };
      }
      return [
        ...pages.map((p) => entry("page", p.id, p.title, p.id)),
        ...(item.contributes.commands || [])
          .filter((c) => pages.some((p) => p.id === c.page))
          .map((c) => entry("command", c.id, c.title, c.page)),
      ];
    });
}
