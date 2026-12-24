import { createContext, useContext } from "react";
import { issue } from "./activityIssues";
import type { Call } from "./history";
import { Page, pages } from "./navigation";
export const Navigate = createContext<((n: number) => void) | undefined>(
  undefined,
);
export function Advice({ row }: { row: Call }) {
  const info = issue(row);
  const nav = useContext(Navigate);
  if (!info) return null;
  const page = Page[info.target];
  return (
    <div className="row guidance">
      <div className="grow">
        <b>{info.title}</b>
        <small>
          {info.hint} 下次从原入口正常使用后，核对同一模型和账号的请求记录。
        </small>
      </div>
      {nav && <button onClick={() => nav(page)}>查看{pages[page][0]}</button>}
    </div>
  );
}
