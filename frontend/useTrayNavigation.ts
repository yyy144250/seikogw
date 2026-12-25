import { useEffect, useState } from "react";
import { Page } from "./navigation";
import { trayDestination } from "./trayNavigation";

export function useTrayNavigation(
  page: number,
  nav: (page: number) => void,
  blocked: boolean,
) {
  const [pending, jump] = useState<{ action: string; page: number }>();
  useEffect(() =>
    window.runtime?.EventsOn?.("tray-open", (action) => {
      const target = trayDestination(action, Page);
      // Never dismiss a dialog or discard a pending save behind the user's back.
      if (
        target === undefined ||
        blocked ||
        document.querySelector("dialog[open]")
      )
        return;
      nav(target);
      jump({ action, page: target });
    }),
  );
  useEffect(() => {
    if (!pending) return;
    if (
      pending.page !== page ||
      blocked ||
      document.querySelector("dialog[open]")
    ) {
      jump(undefined);
      return;
    }
    // Explicit menu navigation wins over asynchronous scroll restoration.
    const section = document.querySelector("main > section");
    section?.dispatchEvent(new Event("tray-jump"));
    section?.scrollTo(0, 0);
    if (pending.action !== "environment") {
      jump(undefined);
      return;
    }
    // The environment action lives on the diagnostics page.
    const env = document.getElementById("environment-check");
    if (env instanceof HTMLButtonElement) env.click();
    jump(undefined);
  }, [pending, page, blocked]);

  // The alert button closes its own dialog in the same React update.
  // Wait for that commit before cancelling the page's scroll restoration.
  return () => {
    nav(Page.home);
    jump({ action: "live", page: Page.home });
  };
}
