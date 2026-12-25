import { useState, useEffect, useRef } from "react";
import { api } from "./desktop";
import { extensionEntries } from "./extensionEntries";
type Item = { id: string; title: string };
export type Extension = {
  builtin?: boolean;
  id: string;
  name: string;
  version: string;
  description: string;
  author: string;
  apiVersion: number;
  directory: string;
  detail: string;
  digest: string;
  state: string;
  permissions: string[] | null;
  grants: string[] | null;
  contributes: {
    pages: Item[] | null;
    commands: (Item & { page: string })[] | null;
    actions: Item[] | null;
  };
};
export function useExtensions(onOpenError?: () => void) {
  const [list, set] = useState<Extension[]>(),
    [message, note] = useState(""),
    [busy, lock] = useState(false);
  const held = useRef(false);
  async function refresh() {
    const next = (await api().Extensions()) || [];
    set(next);
    // Only registry changes invalidate a ticket being previewed.
    if (list && JSON.stringify(list) !== JSON.stringify(next))
      window.dispatchEvent(new Event("seikogw:extensions-changed"));
  }
  async function act(f: () => Promise<unknown>, ok = "") {
    if (held.current) return;
    held.current = true;
    lock(true);
    note("");
    try {
      await f();
      await refresh();
      note(ok);
    } catch (e) {
      note(typeof e === "string" ? e : "扩展操作失败，请重新检查目录与权限。");
      try {
        await refresh();
      } catch {
        set(undefined);
        window.dispatchEvent(new Event("seikogw:extensions-changed"));
      }
    } finally {
      held.current = false;
      lock(false);
    }
  }
  useEffect(() => {
    void act(async () => {});
  }, []);
  const open = (id: string, page: string) =>
    act(async () => {
      try {
        await api().OpenExtension(id, page);
      } catch (error) {
        onOpenError?.();
        throw error;
      }
    });
  return {
    list,
    message,
    busy,
    act,
    open,
    entries: extensionEntries(list, open),
  };
}
