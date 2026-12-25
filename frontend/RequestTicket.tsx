import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Copy, Ticket } from "lucide-react";
import { api } from "./desktop";
import { Panel } from "./Panel";
import { ticketActions, copyTicket } from "./ticketActions";

type Action = ReturnType<typeof ticketActions>[number];

export default function RequestTicket({ requestID }: { requestID: string }) {
  const [list, update] = useState<{ actions: Action[]; current: number }>();
  const [selection, select] = useState<Action>();
  const version = useRef(0);
  useEffect(() => {
    function reload() {
      const current = ++version.current;
      select(undefined);
      update(undefined);
      if (!api().Extensions || !api().ExtensionTicket) return;
      api()
        .Extensions()
        .then((list) => {
          if (current === version.current)
            update({ actions: ticketActions(list), current });
        })
        .catch(() => {});
    }
    reload();
    window.addEventListener("seikogw:extensions-changed", reload);
    return () => {
      ++version.current;
      window.removeEventListener("seikogw:extensions-changed", reload);
    };
  }, []);
  if (!list?.actions.length) return null;
  const { actions, current } = list;
  return (
    <>
      <button
        type="button"
        className="briefTrigger"
        style={{ marginLeft: 0 }}
        onClick={(e) => {
          e.currentTarget.focus({ preventScroll: true });
          select(actions[0]);
        }}
      >
        <Ticket size={15} />
        生成工单
      </button>
      {selection && (
        <Panel title="预览工单" close={() => select(undefined)}>
          <section className="briefBody">
            {actions.length > 1 && (
              <select
                aria-label="工单模板"
                value={actions.indexOf(selection)}
                onChange={(e) => select(actions[Number(e.target.value)])}
              >
                {actions.map((a, i) => (
                  <option key={a.owner + ":" + a.id} value={i}>
                    {a.label} ({a.owner})
                  </option>
                ))}
              </select>
            )}
            <small style={{ overflowWrap: "anywhere" }}>
              {selection.label}（{selection.owner}） ·
              仅包含当前请求的脱敏摘要和模板文字。复制前请核对全文，工单不会自动发送。
            </small>
            <TicketPreview
              key={selection.owner + ":" + selection.id}
              action={selection}
              requestID={requestID}
              valid={() => version.current === current}
            />
          </section>
        </Panel>
      )}
    </>
  );
}

function TicketPreview({
  action,
  requestID,
  valid,
}: {
  action: Action;
  requestID: string;
  valid: () => boolean;
}) {
  const [text, render] = useState("");
  const [status, say] = useState("正在准备脱敏工单…");
  const [busy, lock] = useState(false);
  const mounted = useRef(false);
  const read = () => api().ExtensionTicket(action.owner, action.id, requestID);
  const expired = "请求或模板已变化，无法复制。请重新打开并核对权限。";
  useLayoutEffect(() => {
    mounted.current = true;
    let live = true;
    read()
      .then((value) => {
        if (live && valid()) {
          render(value);
          say("");
        }
      })
      .catch(() => {
        if (live) say(expired);
      });
    return () => {
      mounted.current = false;
      live = false;
    };
  }, [action, requestID]);
  async function copy() {
    lock(true);
    say("");
    try {
      const ok = await copyTicket(
        text,
        read,
        () => valid() && mounted.current,
        (value) => window.runtime.ClipboardSetText(value),
      );
      if (!ok) render("");
      say(ok ? "工单已复制" : expired);
    } catch {
      render("");
      say("复制失败，请检查扩展权限和剪贴板后重新打开。");
    } finally {
      lock(false);
    }
  }
  return (
    <>
      {text && (
        <pre className="briefText" tabIndex={0}>
          {text}
        </pre>
      )}
      <div className="row">
        <small role="status" className="grow">
          {status}
        </small>
        {text && (
          <button
            type="button"
            className="primary"
            disabled={busy}
            onClick={copy}
          >
            <Copy size={15} />
            复制工单
          </button>
        )}
      </div>
    </>
  );
}
