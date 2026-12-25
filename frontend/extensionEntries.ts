import type { Extension } from "./useExtensions";
import type { ExtensionEntry } from "./navigation";

export function extensionEntries(
  list: Extension[] | undefined,
  open: (id: string, page: string) => void,
): ExtensionEntry[] {
  const active = (list || []).filter((item) => item.state === "active");
  // Pinned sidebar pages have no room for an owner label.
  const builtins = new Set(
    active.flatMap((item) =>
      item.builtin ? (item.contributes.pages || []).map((p) => p.title) : [],
    ),
  );
  return active.flatMap((item) => {
    const pages = item.contributes.pages || [];
    function entry(
      kind: ExtensionEntry["kind"],
      id: string,
      title: string,
      page: string,
    ): ExtensionEntry {
      return {
        id: [item.id, kind, id].join(":"),
        title:
          !item.builtin && kind === "page" && builtins.has(title)
            ? title + "（本地）"
            : title,
        owner: item.builtin ? "SeikoGW 内置" : "本地 · " + item.name,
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
