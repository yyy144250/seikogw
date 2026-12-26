import { createContext, useContext } from "react";
import { Navigate } from "./Advice";
import { selectView } from "./Explore";
import { Page } from "./navigation";
export const WithinSession = createContext(false);
export function SessionLink({
  id,
  snapshot,
  label = "查看关联会话",
  openGrowth,
}: {
  id: string;
  snapshot?: number;
  label?: string;
  openGrowth?: boolean;
}) {
  const nav = useContext(Navigate);
  const within = useContext(WithinSession);
  if (!nav || !id || within) return null;
  return (
    <button
      onClick={() => {
        selectView("session-request", {
          Request: id,
          Snapshot: snapshot,
          openGrowth,
        });
        nav(Page.sessions);
      }}
    >
      {label}
    </button>
  );
}
