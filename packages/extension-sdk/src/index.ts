import { isSummary, type Period, type UsageSummary } from "./usage.js";

export type { Period, UsageSummary };
export type Theme = "light" | "dark";
export type HostInfo = Readonly<{
  name: string;
  apiVersion: 1;
  version: string;
}>;
export type ExtensionInfo = Readonly<{
  id: string;
  name: string;
  version: string;
  permissions: readonly string[];
}>;

export interface CallOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
}

export class SeikoError extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message);
    this.name = "SeikoError";
  }
}

interface Connection {
  host: HostInfo;
  extension: ExtensionInfo;
  theme: Theme;
  port: MessagePort;
}

type Complete = (value?: unknown, error?: SeikoError) => void;
const isTheme = (value: unknown): value is Theme =>
  value === "light" || value === "dark";
const invalid = () => new SeikoError("protocol", "宿主返回了无法识别的数据");

class Client {
  #connection?: Connection;
  #closed?: SeikoError;
  #changes = new Set<(theme: Theme) => void>();
  #pending = new Map<string, Complete>();
  #next = 1;
  #ready: Promise<void>;

  constructor() {
    // Register at module evaluation. Waiting for the first React effect could
    // lose the host's one-time port transfer.
    this.#ready = new Promise((resolve, reject) => {
      const timeout = setTimeout(() => {
        this.#shutdown(
          new SeikoError("timeout", "连接 SeikoGW 超时，请重新加载扩展"),
        );
      }, 10000);
      const init = (event: MessageEvent) => {
        const { data, ports, source } = event;
        // In a dedicated native page the parent is the window itself.
        // Authorization remains with the host, never this source check.
        if (source !== window.parent || data?.type !== "seiko.init") return;
        const { host, extension, theme } = data;
        if (
          data.v !== 1 ||
          host?.apiVersion !== 1 ||
          ports.length !== 1 ||
          !isTheme(theme) ||
          !Array.isArray(extension?.permissions) ||
          ![
            host.name,
            host.version,
            extension.id,
            extension.name,
            extension.version,
            ...extension.permissions,
          ].every((item) => typeof item === "string")
        ) {
          this.#shutdown(invalid());
          return;
        }
        const port = ports[0];
        this.#connection = {
          host: Object.freeze(host),
          extension: Object.freeze({
            ...extension,
            permissions: Object.freeze(extension.permissions),
          }),
          theme,
          port,
        };
        port.onmessage = ({ data }) => this.#receive(data);
        port.onmessageerror = () => this.#shutdown(invalid());
        port.postMessage({ type: "ready", v: 1 });
        this.#stopWaiting();
        resolve();
      };
      this.#stopWaiting = (error) => {
        clearTimeout(timeout);
        window.removeEventListener("message", init);
        if (error) reject(error);
      };
      window.addEventListener("message", init);
      window.addEventListener("pagehide", this.dispose);
    });
    // A page may query the SDK only after a click, even after the handshake expired.
    this.#ready.catch(() => {});
  }

  #stopWaiting: (error?: SeikoError) => void = () => {};

  ready(): Promise<void> {
    return this.#closed ? Promise.reject(this.#closed) : this.#ready;
  }

  #current() {
    if (this.#closed) throw this.#closed;
    if (!this.#connection)
      throw new SeikoError("not_ready", "请先等待 seiko.ready()");
    return this.#connection;
  }

  get host(): HostInfo {
    return this.#current().host;
  }
  get extension(): ExtensionInfo {
    return this.#current().extension;
  }
  get theme(): Theme {
    return this.#current().theme;
  }

  onThemeChange(fn: (theme: Theme) => void): () => void {
    if (this.#closed) throw this.#closed;
    this.#changes.add(fn);
    return () => {
      this.#changes.delete(fn);
    };
  }

  #receive(msg: MessageEvent["data"]) {
    if (this.#closed) return;
    switch (msg?.type) {
      case "close":
        this.dispose();
        break;
      case "theme":
        if (!isTheme(msg.theme)) return;
        this.#current().theme = msg.theme;
        this.#changes.forEach((fn) => fn(msg.theme));
        break;
      case "result": {
        const complete = this.#pending.get(msg.id);
        if (!complete) return; // duplicate or canceled
        const { error } = msg;
        if (!error) complete(msg.value);
        else if (
          typeof error.code === "string" &&
          typeof error.message === "string"
        )
          complete(undefined, new SeikoError(error.code, error.message));
        else complete(undefined, invalid());
      }
    }
  }

  readonly usage = {
    summary: async (
      { period }: { period: Period },
      options: CallOptions = {},
    ): Promise<UsageSummary> => {
      const { signal, timeoutMs = 10000 } = options;
      if (
        !["today", "7d", "30d"].includes(period) ||
        !Number.isInteger(timeoutMs) ||
        timeoutMs < 1 ||
        timeoutMs > 60000
      ) {
        throw new SeikoError("invalid_params", "无效的用量时段或超时设置");
      }
      if (signal?.aborted) throw new SeikoError("canceled", "查询已取消");
      if (this.#closed) throw this.#closed;
      const id = String(this.#next++);
      return new Promise((resolve, reject) => {
        const cancel = (code: "canceled" | "timeout") => {
          this.#connection?.port.postMessage({ type: "cancel", id });
          complete(
            undefined,
            new SeikoError(
              code,
              code === "timeout" ? "查询超时" : "查询已取消",
            ),
          );
        };
        const abort = () => cancel("canceled");
        const timer = setTimeout(() => cancel("timeout"), timeoutMs);
        const complete: Complete = (value, error) => {
          if (!this.#pending.delete(id)) return;
          clearTimeout(timer);
          signal?.removeEventListener("abort", abort);
          if (error) reject(error);
          else if (isSummary(value, period)) resolve(value);
          else reject(invalid());
        };
        this.#pending.set(id, complete);
        signal?.addEventListener("abort", abort, { once: true });
        this.ready()
          .then(() => {
            if (this.#pending.has(id))
              this.#current().port.postMessage({
                type: "call",
                id,
                method: "usage.summary",
                params: { period },
              });
          })
          .catch(() => complete(undefined, invalid()));
      });
    },
  };

  #shutdown(reason: SeikoError) {
    if (this.#closed) return;
    this.#closed = reason;
    this.#stopWaiting(reason);
    window.removeEventListener("pagehide", this.dispose);
    this.#changes.clear();
    this.#pending.forEach((finish) => finish(undefined, reason));
    this.#connection?.port.close();
    this.#connection = undefined;
  }

  dispose = () => this.#shutdown(new SeikoError("closed", "扩展页面已关闭"));
}

export const seiko = new Client();
