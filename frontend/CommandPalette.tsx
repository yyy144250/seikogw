import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Search, X } from "lucide-react";
import { Dialog } from "./Panel";
import {
  commands,
  findCommands,
  paletteShortcut,
  type Command,
  type CommandActions,
} from "./navigation";
import "./styles/commands.css";

const key = "seiko.commands.recent.v1";
function recentCommands(): string[] {
  try {
    const value = JSON.parse(localStorage.getItem(key) || "[]");
    if (Array.isArray(value))
      return value.filter((v) => typeof v === "string").slice(0, 5);
  } catch {}
  return [];
}

type Props = CommandActions & { nav: (page: number) => void; busy: boolean };
export function CommandPalette(props: Props) {
  const [open, show] = useState(false);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const editing =
        e.target instanceof Element &&
        !!e.target.closest("input,textarea,select,[contenteditable]");
      if (
        !paletteShortcut(
          e,
          editing || props.busy || !!document.querySelector("dialog[open]"),
        )
      )
        return;
      e.preventDefault();
      show(true);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [props.busy]);
  return (
    <>
      <button
        className="openCommands"
        aria-label="搜索功能"
        aria-keyshortcuts="Meta+K"
        title="搜索功能 (⌘K)"
        disabled={props.busy}
        onClick={() => show(true)}
      >
        <Search />
        <span>搜索功能</span>
        <kbd>⌘K</kbd>
      </button>
      {open && (
        <Results
          all={commands(props.nav, props)}
          blocked={props.busy}
          close={() => show(false)}
        />
      )}
    </>
  );
}

function Results({
  all,
  close,
  blocked,
}: {
  all: Command[];
  close: () => void;
  blocked: boolean;
}) {
  const [recent] = useState(recentCommands);
  const [query, set] = useState("");
  const [cursor, move] = useState(0);
  const list = useRef<HTMLDivElement>(null);
  const results = findCommands(all, query, recent);
  const index = Math.min(cursor, results.length - 1);
  useLayoutEffect(() => {
    list.current
      ?.querySelector("[aria-selected=true]")
      ?.scrollIntoView({ block: "nearest" });
  }, [index, query]);

  function select(item: Command) {
    if (blocked) return;
    try {
      localStorage.setItem(
        key,
        JSON.stringify(
          [item.id, ...recent.filter((id) => id !== item.id)].slice(0, 5),
        ),
      );
    } catch {}
    close();
    item.run();
  }
  return (
    <Dialog className="formDialog commandDialog" title="搜索功能" close={close}>
      <div className="commandField">
        <Search />
        <input
          data-initial-focus="true"
          placeholder="搜索功能，如项目周报、请求用途…"
          aria-label="搜索页面、报表或扩展命令"
          role="combobox"
          autoComplete="off"
          aria-controls="commandItems"
          aria-expanded="true"
          aria-activedescendant={index >= 0 ? "command-" + index : undefined}
          value={query}
          onChange={(e) => {
            set(e.target.value);
            move(0);
          }}
          onKeyDown={(e) => {
            if (
              e.nativeEvent.isComposing ||
              e.keyCode === 229 ||
              !results.length
            )
              return;
            if (e.key === "ArrowDown" || e.key === "ArrowUp") {
              e.preventDefault();
              move(
                (index + (e.key === "ArrowUp" ? -1 : 1) + results.length) %
                  results.length,
              );
            } else if (e.key === "Enter" && !e.repeat) {
              e.preventDefault();
              select(results[index]);
            }
          }}
        />
        <button className="bare" aria-label="关闭" onClick={close}>
          <X />
        </button>
      </div>
      <div ref={list} role="listbox" id="commandItems" aria-label="搜索结果">
        {results.map(({ id, title, hint, icon: Icon }, i) => (
          <button
            key={id}
            role="option"
            id={"command-" + i}
            tabIndex={-1}
            aria-selected={index === i}
            onMouseDown={(e) => e.preventDefault()}
            disabled={blocked}
            onClick={() => select(results[i])}
          >
            <Icon />
            <span>{title}</span>
            <small>
              {!query && recent.includes(id) ? "最近 · " : ""}
              {hint}
            </small>
          </button>
        ))}
        {!results.length && <p role="status">未找到匹配项，请换个关键词。</p>}
      </div>
      <div className="commandHelp">↑ ↓ 选择　　回车打开　　Esc 关闭</div>
    </Dialog>
  );
}
