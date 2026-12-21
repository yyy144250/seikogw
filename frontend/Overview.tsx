import {
  Boxes,
  Server,
  KeyRound,
  Activity,
  ArrowRight,
  ShieldCheck,
} from "lucide-react";

import { metrics } from "./common";
import type { DesktopUI } from "./useDesktop";
export function Overview({
  rows,
  usage,
  nav,
  primary,
  list,
  quick,
}: Pick<DesktopUI, "rows" | "usage" | "nav"> & {
  primary: React.ReactNode;
  list: React.ReactNode;
  quick: React.ReactNode;
}) {
  return (
    <>
      <div className="hero">
        <div className="eyebrow">
          <span />
          SEIKOGW　/　LOCAL
        </div>
        <h1>个人 AI 网关</h1>
        <p>在本机管理模型、密钥与调用用量。</p>
        {rows.length ? (
          <button className="primary" onClick={() => nav(3)}>
            <Server />
            管理网关
          </button>
        ) : (
          primary
        )}
      </div>
      {metrics([
        [Boxes, "已启用供应商", rows.filter((p) => p.Enabled).length],
        [KeyRound, "已配置密钥", rows.reduce((n, p) => n + p.Keys.length, 0)],
        [Activity, "本次请求", usage.Requests ?? 0],
      ])}
      {rows.length ? (
        <>
          <div className="section">
            <h2>我的供应商</h2>
            <button className="link" onClick={() => nav(1)}>
              管理全部
              <ArrowRight />
            </button>
          </div>
          {list}
        </>
      ) : (
        quick
      )}
      <footer>
        <ShieldCheck />
        密钥保存在本机 SQLite 或通过环境变量提供
      </footer>
    </>
  );
}
