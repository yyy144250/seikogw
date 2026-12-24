import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "./desktop";

const key = "seikogw.reference.auto";
const day = 86400000;
export function useReference(read: () => Promise<void>) {
  const [auto, setAuto] = useState(() => localStorage.getItem(key) === "on");
  const [status, set] = useState("");
  const active = useRef(false);
  const enable = useCallback((on: boolean) => {
    localStorage.setItem(key, on ? "on" : "off");
    setAuto(on);
  }, []);
  const update = useCallback(
    async (clear: boolean) => {
      if (active.current) return;
      active.current = true;
      set("更新中…");
      try {
        if (clear) enable(false);
        await api().UpdateReference(clear);
        if (clear) localStorage.removeItem(key + ".at");
        else localStorage.setItem(key + ".at", String(Date.now()));
        await read();
        set(clear ? "已移除" : "已更新");
      } catch (e) {
        set("更新失败 · " + String(e));
      } finally {
        active.current = false;
      }
    },
    [read, enable],
  );
  useEffect(() => {
    if (!auto) return;
    function check() {
      const age = Date.now() - Number(localStorage.getItem(key + ".at"));
      if (!(age >= 0 && age < day)) void update(false);
    }
    check();
    const timer = setInterval(check, 3600000);
    return () => clearInterval(timer);
  }, [auto, update]);
  return { auto, enable, status, update, pending: status === "更新中…" };
}
