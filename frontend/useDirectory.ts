import { useReference } from "./useReference";
// useDirectory.ts：读取并缓存对外模型目录，供模型库和客户端接入页共用。
import { useEffect, useState, useCallback, useRef } from "react";
import {
  api,
  type PlanAccount,
  type PublishedModel,
  type State,
} from "./desktop";
import {
  modelSources,
  sourceKey,
  syncQueue,
  syncFailure,
  type SyncStatus,
} from "./modelSources";

export function useDirectory(state?: State) {
  const [directory, setDirectory] = useState<PublishedModel[]>([]);
  const [plans, setPlans] = useState<PlanAccount[]>([]);
  const [planError, setPlanError] = useState(false);
  const [status, setStatus] = useState<Record<string, SyncStatus>>({});
  const version = useRef(0);
  const readDirectory = useCallback(async () => {
    const v = ++version.current;
    const list = await api().Directory();
    if (v === version.current) setDirectory(list);
  }, []);
  const reference = useReference(readDirectory);
  const [queue] = useState(() =>
    syncQueue(async (s) => {
      const id = sourceKey(s);
      setStatus((old) => ({ ...old, [id]: { state: "loading" } }));
      let result: SyncStatus = { state: "ready" };
      try {
        await api().SyncSource(s.Provider, s.Key, s.Plan);
      } catch (err) {
        result = syncFailure(err, !!s.Plan);
      }
      if (
        result.state === "ready" ||
        (result.state === "failed" && result.saved)
      ) {
        try {
          await readDirectory();
        } catch {
          result = {
            state: "failed",
            message: "目录已保存，重新读取失败，请刷新页面。",
            account: false,
            saved: true,
          };
        }
      }
      setStatus((old) => ({ ...old, [id]: result }));
    }),
  );
  useEffect(() => {
    if (!state) return;
    let live = true;
    api()
      .PlanAccounts()
      .then((list) => {
        if (live) {
          setPlans(list);
          setPlanError(false);
        }
      })
      .catch(() => {
        if (live) setPlanError(true);
      });
    return () => {
      live = false;
    };
  }, [state]);
  const sources = modelSources(state?.Providers ?? [], plans);
  useEffect(() => {
    queue.reconcile(sources);
  }, [state, plans, queue]);
  const latest = useRef(sources);
  latest.current = sources;
  useEffect(() => {
    const timer = setInterval(
      () => latest.current.forEach((s) => queue.refresh(s)),
      6 * 3600_000,
    );
    return () => clearInterval(timer);
  }, [queue]);
  function refreshSource(provider: number, key: number, plan: string) {
    const s = sources.find(
      (x) => x.Provider === provider && x.Key === key && x.Plan === plan,
    );
    if (s) queue.refresh(s);
  }
  return {
    reference,
    directory,
    readDirectory,
    plans,
    planError,
    sources,
    sourceStatus: status,
    refreshSource,
  };
}
