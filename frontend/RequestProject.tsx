import { useState } from "react";
import { FolderOpen } from "lucide-react";
import { api } from "./desktop";
import { projectLink, projectSource } from "./projectIdentity";
import type { Call } from "./history";
import { Disclosure } from "./Disclosure";

export function RequestProject({ row }: { row: Call }) {
  const [current, setCurrent] = useState(row);
  const [name, setName] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const key = projectLink(current);
  async function update(change: () => Promise<unknown>) {
    if (busy) return;
    setBusy(true);
    try {
      await change();
      window.dispatchEvent(new Event("project-updated"));
      const { Rows } = await api().Activity({ ID: row.ID });
      if (!Rows[0]) throw new Error("无法读取项目，请刷新记录。");
      setCurrent(Rows[0]);
      setMessage("已重新读取项目归属。");
      setName("");
    } catch (e) {
      setMessage(String(e));
    } finally {
      setBusy(false);
    }
  }
  const task = current.Task?.ID;
  if (!key && !task)
    return (
      <small>
        {current.ProjectSource === "session"
          ? current.Project + " · 在会话复盘中管理关联"
          : "项目未归属 · 可从关联会话或专属终端绑定"}
      </small>
    );
  return (
    <Disclosure
      icon={FolderOpen}
      title={current.Project || "项目未归属"}
      meta={projectSource(current)}
    >
      {current.Revision && (
        <small>关联时的 Git 提交 · {current.Revision.slice(0, 9)}</small>
      )}
      {current.ProjectID && (
        <form
          className="row"
          onSubmit={(e) => {
            e.preventDefault();
            if (name.trim())
              update(() =>
                api().RenameProject(current.ProjectID!, name.trim()),
              );
          }}
        >
          <input
            className="grow"
            placeholder="新的项目显示名"
            aria-label="新的项目显示名"
            maxLength={80}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          <button type="submit" disabled={busy || !name.trim()}>
            更改项目名
          </button>
        </form>
      )}
      <small>
        更名对同一项目的全部记录生效。任务关联覆盖此任务下的全部请求，优先于专属终端。
      </small>
      <div className="row">
        {task && (
          <button
            disabled={busy}
            onClick={() => update(() => api().Project(task, false))}
          >
            {current.Project ? "重新关联任务" : "为任务选择项目"}
          </button>
        )}
        {key && (
          <button
            disabled={busy}
            onClick={() => update(() => api().Project(key, true))}
          >
            {current.ProjectSource === "launcher"
              ? "解除该入口全部请求的关联"
              : "解除该任务全部请求的关联"}
          </button>
        )}
      </div>
      {message && <small role="status">{message}</small>}
    </Disclosure>
  );
}
