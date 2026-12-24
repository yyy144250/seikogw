import { useReference } from "./useReference";
// useDirectory.ts：读取并缓存对外模型目录，供模型库和客户端接入页共用。
import { useEffect, useState, useCallback, useRef } from "react";
import {
  api,
  type PlanAccount,
  type PublishedModel,
  type State,
} from "./desktop";
import { modelSources, sourceKey, syncQueue } from "./modelSources";

export function useDirectory(state?: State) {
  const [directory, setDirectory] = useState<PublishedModel[]>([]);
  const [plans, setPlans] = useState<PlanAccount[]>([]);
  const [planError, setPlanError] = useState(false);
  const [status, setStatus] = useState<
    Record<string, "loading" | "failed" | "ready">
  >({});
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
      setStatus((old) => ({ ...old, [id]: "loading" }));
      try {
        await api().SyncSource(s.Provider, s.Key, s.Plan);
        await readDirectory();
        setStatus((old) => ({ ...old, [id]: "ready" }));
      } catch {
        setStatus((old) => ({ ...old, [id]: "failed" }));
      }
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
