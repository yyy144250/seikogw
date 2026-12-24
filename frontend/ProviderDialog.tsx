import { Dialog } from "./Panel";
// ProviderDialog.tsx：添加或补填密钥的弹窗。提交后由后端写入本机存储。
import { buddyURL } from "./common";
import { X } from "lucide-react";
import { useState, type FormEvent } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
export function ProviderDialog({
  initial,
  discover,
  say,
  go,
  error,
  busy,
  id,
  current,
  run,
  close,
  choose,
}: { initial: NonNullable<DesktopUI["modal"]> } & Pick<
  DesktopUI,
  | "discover"
  | "say"
  | "go"
  | "error"
  | "busy"
  | "id"
  | "current"
  | "run"
  | "close"
  | "choose"
>) {
  const { kind: modal } = initial;
  const replacing = modal === "补填密钥" || modal === "更新本地密钥";
  const [name, setName] = useState(initial.name),
    [value, change] = useState(replacing ? "" : initial.value),
    [mode, setMode] = useState("local");
  const env = mode === "env";
  const buddy = current?.URL.replace(/\/+$/, "") === buddyURL;
  function save(e: FormEvent) {
    e.preventDefault();
    run(async () => {
      if (modal === "移除密钥" || modal === "删除供应商") {
        await api().Remove(id, Number(value));
        choose(0);
      } else if (modal === "添加供应商") {
        await api().Add(name, value);
        const res = await api().State();
        choose(res.Providers.find((p) => p.Name === name.trim())!.ID);
        go(1);
      } else if (modal === "编辑供应商") await api().Edit(id, name, value);
      else {
        if (buddy && !env && !/^ck_\S+$/.test(value.trim()))
          throw new Error("请填写 ck_ 开头的 CodeBuddy API 密钥");
        if (mode === "local")
          await api().SaveLocalKey(
            id,
            replacing ? Number(initial.value) : 0,
            name,
            buddy ? value.trim() : value,
          );
        else await api().AddKey(id, name, buddy ? value.trim() : value, env);
        close();
        say("密钥已保存，已启用的账号会自动同步模型");
        discover(id, modal === "更新本地密钥" ? Number(initial.value) : 0);
        return;
      }
      close();
      say("已保存");
    });
  }
  return (
    <Dialog title={modal} busy={busy} close={close} dismissOutside>
      <form onSubmit={save}>
        <div className="section">
          <h2>{modal}</h2>
          <button type="button" disabled={busy} onClick={close} aria-label="关闭">
            <X />
          </button>
        </div>
        {(replacing || modal === "添加密钥") && (
          <small>保存后自动查询供应商模型目录，不发送推理请求。</small>
        )}
        {error && <div className="error">{error}</div>}
        {modal === "移除密钥" || modal === "删除供应商" ? (
          <p>
            确认{modal}「{name}
            」？此操作无法撤销。最后一把密钥移除时将停用供应商。
          </p>
        ) : (
          <>
            <label>
              {replacing || modal === "添加密钥" ? "密钥备注" : "供应商名称"}
              <input
                required
                readOnly={replacing}
                data-initial-focus={!replacing}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={
                  replacing || modal === "添加密钥"
                    ? "例如 work"
                    : "例如 DeepSeek"
                }
              />
            </label>
            {!replacing && modal !== "添加密钥" && (
              <label>
                API 地址
                <input
                  required
                  type="url"
                  placeholder="https://example.com/v1"
                  value={value}
                  onChange={(e) => change(e.target.value)}
                />
                <small>保存后可继续添加密钥。请确认地址属于可信供应商。</small>
              </label>
            )}
            {(replacing || modal === "添加密钥") && (
              <>
                {!replacing && (
                  <label>
                    保存方式
                    <select
                      value={mode}
                      onChange={(e) => {
                        setMode(e.target.value);
                        change("");
                      }}
                    >
                      <option value="local">本地明文（SQLite）</option>

                      <option value="env">环境变量引用</option>
                    </select>
                  </label>
                )}{" "}
                {modal === "补填密钥" && (
                  <p>请重新粘贴 API Key，保存后沿用原备注和开关。</p>
                )}
                <label>
                  {env ? "变量名" : "API Key"}
                  <input
                    autoComplete="off"
                    data-initial-focus={replacing}
                    type={env ? "text" : "password"}
                    placeholder={
                      env
                        ? "SEIKOGW_PROVIDER_WORK"
                        : buddy
                          ? "ck_… CodeBuddy API 密钥"
                          : "输入厂商密钥"
                    }
                    required
                    value={value}
                    onChange={(e) => change(e.target.value)}
                  />
                  <small>
                    {env
                      ? "从 Finder 启动时通常无法读取终端 export 的变量。"
                      : mode === "local"
                        ? "密钥以明文保存在本机 SQLite，能读取数据库或备份的人可以使用它。"
                        : "凭证绑定到 " + current?.URL}
                  </small>
                </label>
                {!env &&
                  current &&
                  new URL(current.URL).origin === "https://api.openai.com" && (
                    <small>
                      请在 platform.openai.com/api-keys 创建密钥。API
                      单独计费，ChatGPT 登录不能代替密钥。
                    </small>
                  )}
              </>
            )}
          </>
        )}
        <div className="row end">
          <button type="button" disabled={busy} onClick={close}>
            取消
          </button>
          <button className="primary" disabled={busy}>
            {modal === "删除供应商" || modal === "移除密钥"
              ? "确认删除"
              : "保存"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}
