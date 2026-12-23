// Updates.tsx：检查软件更新并打开发布页。下载和替换由用户决定。
import { useEffect, useCallback, useState, useRef } from "react";
import { Download, RefreshCw } from "lucide-react";
import { api, type UpdateResult } from "./desktop";
import { Switch } from "./common";

const preference = "seikogw.autoUpdateCheck";
export function useUpdates() {
  const [current, setVersion] = useState("");
  const [auto, setAuto] = useState(() => {
    try {
      return localStorage.getItem(preference) !== "off";
    } catch {
      return false;
    }
  });
  const [result, setResult] = useState<UpdateResult>();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [checked, setChecked] = useState("");
  const active = useRef(false);
  const check = useCallback(async () => {
    if (active.current) return;
    active.current = true;
    setLoading(true);
    setError("");
    try {
      setResult(await api().CheckUpdate());
      setChecked(new Date().toLocaleString());
    } catch (e) {
      setError(String(e));
    } finally {
      active.current = false;
      setLoading(false);
    }
  }, []);
  useEffect(() => {
    api()
      .AppVersion()
      .then(setVersion)
      .catch(() => setError("无法读取应用版本"));
  }, []);
  useEffect(() => {
    if (!auto || !current || current === "dev") return;
    void check();
    const timer = setInterval(check, 24 * 60 * 60 * 1000);
    return () => clearInterval(timer);
  }, [current, auto, check]);
  function toggle() {
    try {
      localStorage.setItem(preference, auto ? "off" : "on");
      setAuto(!auto);
    } catch {
      setError("无法保存更新偏好");
    }
  }
  async function open(download = false) {
    try {
      await api().OpenRelease(
        result?.Latest || "",
        download ? result?.Format || "" : "",
      );
    } catch (e) {
      setError(String(e));
    }
  }
  return {
    current,
    auto,
    result,
    error,
    loading,
    checked,
    check,
    toggle,
    open,
  };
}
export function Updates({
  updates: u,
}: {
  updates: ReturnType<typeof useUpdates>;
}) {
  const { current, result, loading } = u;
  const dev = current === "dev";
  return (
    <article className="updatePanel">
      <div className="row">
        <h2 className="grow">软件更新</h2>
        <button disabled={loading || !current} onClick={u.check}>
          <RefreshCw className={loading ? "spin" : ""} />
          {loading ? "检查中…" : "检查更新"}
        </button>
      </div>
      <p>
        当前版本 · {dev ? "本地开发版" : current || "读取中…"}
        {u.checked && "　上次检查 · " + u.checked}
      </p>
      {!dev && (
        <div className="row">
          <span className="grow">
            自动检查更新
            <small>
              启动时及运行期间每 24 小时查询 GitHub。
              {current.includes("-") ? "包含测试版。" : "仅检查正式版。"}
            </small>
          </span>
          <Switch label="自动检查更新" on={u.auto} toggle={u.toggle} />
        </div>
      )}
      {u.error && <p role="alert">{u.error}</p>}
      <div className="row">
        <b className="grow">
          {result
            ? !result.Latest
              ? "暂无匹配本机架构的版本"
              : dev
                ? "可下载版本 " + result.Latest
                : result.Available
                  ? "发现新版本 " + result.Latest
                  : "当前已是最新版本"
            : "GitHub Releases"}
        </b>
        <button onClick={() => u.open()}>查看发布说明</button>
        {(result?.Available || (dev && result?.Format)) && (
          <button className="primary" onClick={() => u.open(true)}>
            <Download />
            下载 {result.Format.toUpperCase()}
          </button>
        )}
      </div>
      <small>
        由浏览器下载。安装前请从菜单栏退出 SeikoGW，再拖入「应用程序」替换旧版。
      </small>
    </article>
  );
}
