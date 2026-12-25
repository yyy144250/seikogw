import { createContext, useContext } from "react";
import { Navigate } from "./Advice";
import { selectView } from "./Explore";
import { Page } from "./navigation";
export const WithinSession = createContext(false);
export function SessionLink({
  id,
  label = "查看关联会话",
}: {
  id: string;
  label?: string;
}) {
  const nav = useContext(Navigate);
  const within = useContext(WithinSession);
  if (!nav || !id || within) return null;
  return (
    <button
      onClick={() => {
        selectView("session-request", id);
        nav(Page.sessions);
      }}
    >
      {label}
    </button>
  );
}
