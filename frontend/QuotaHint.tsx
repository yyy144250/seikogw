// QuotaHint.tsx：当额度窗口剩余过低或快照过期时，提示用户手动刷新或切换。
import { useEffect, useState } from "react";
import { quotaHint, type Subscription } from "./subscription";
export function QuotaHint({ snapshot }: { snapshot: Subscription }) {
  const [, tick] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => tick((n) => n + 1), 30000);
    return () => clearInterval(timer);
  }, []);
  const hint = quotaHint(snapshot, Date.now());
  return hint ? (
    <small className="quotaHint" role="status">
      {hint}
    </small>
  ) : null;
}
