import { lazy, Suspense } from "react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { Page } from "./navigation";

// Keep coaching, comparison and formatting code off the initial route
// when the user hasn't marked a session yet.
const WatchEntries = lazy(() => import("./WatchEntries"));

export function CostWatches({
  nav,
  refresh,
}: {
  nav: (page: typeof Page.sessions) => void;
  refresh: number;
}) {
  const { data } = useReport(["cost-watches", refresh], () =>
    api().CostWatches(),
  );
  if (!data?.length) return null;
  return (
    <Suspense fallback={<small role="status">正在读取观察标记…</small>}>
      <WatchEntries data={data} nav={nav} />
    </Suspense>
  );
}
