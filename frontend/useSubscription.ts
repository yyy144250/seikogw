// useSubscription.ts：按需查询 Codex 登录身份和额度。结果只留在当前页面内存中。
import { useState } from "react";
import { api } from "./desktop";
import type { Subscription } from "./subscription";
export function useSubscription() {
  const [subscription, set] = useState<Subscription>();
  const [masked, mask] = useState(true);
  const [reading, wait] = useState(false);
  const [accountError, fail] = useState("");
  function forget() {
    set(undefined);
    mask(true);
    fail("");
  }
  async function refreshSubscription() {
    if (reading) return;
    wait(true);
    fail("");
    try {
      const next = await api().CodexAccount();
      if (next.Identity?.Email !== subscription?.Identity?.Email) mask(true);
      set(next);
    } catch (e) {
      forget();
      fail(String(e));
    } finally {
      wait(false);
    }
  }
  return {
    subscription,
    reading,
    masked,
    mask,
    forget,
    accountError,
    refreshSubscription,
  };
}
