import { once } from "node:events";
import assert from "node:assert/strict";
import test from "node:test";

const init = {
  type: "seiko.init",
  v: 1,
  theme: "light",
  host: { name: "SeikoGW", apiVersion: 1, version: "test" },
  extension: {
    id: "sample",
    name: "Example",
    version: "1.0.0",
    permissions: ["usage:read-summary"],
  },
};

function usage(period) {
  return {
    period,
    from: 0,
    until: 100,
    requests: 2,
    success: 1,
    failed: 0,
    canceled: 1,
    unconfirmed: 0,
    known: 1,
    input: 15,
    output: 0,
    cached: null,
    cacheReported: 0,
    subscription: 1,
    priced: 0,
    costUSD: null,
    costAccess: false,
  };
}

let n = 0;
async function open(t) {
  globalThis.window = Object.assign(new EventTarget(), { parent: {} });
  const { seiko } = await import("../dist/index.js?test=" + ++n);
  const { port1, port2 } = new MessageChannel();
  t.after(() => {
    seiko.dispose();
    port1.close();
    port2.close();
    delete globalThis.window;
  });
  function send(data = init, source = window.parent) {
    window.dispatchEvent(
      Object.assign(new Event("message"), {
        source,
        data: structuredClone(data),
        ports: [port2],
      }),
    );
  }
  function next() {
    return once(port1, "message").then(([msg]) => msg);
  }
  async function connect() {
    const ready = next();
    send();
    await seiko.ready();
    assert.deepEqual(await ready, { type: "ready", v: 1 });
  }
  return { seiko, port: port1, next, send, connect };
}

test("initializes once from parent with a port and compatible version", async (t) => {
  const { seiko, send, connect, port } = await open(t);
  send(init, {});
  assert.throws(() => seiko.host, { code: "not_ready" });
  await connect();
  send({ ...init, theme: "dark" });
  assert.equal(seiko.theme, "light");
  assert.deepEqual(seiko.host, init.host);
  assert.deepEqual(seiko.extension, init.extension);
  assert.throws(() => seiko.extension.permissions.push("usage:read-cost"));
  const change = new Promise((resolve) => {
    const off = seiko.onThemeChange((theme) => {
      off();
      resolve(theme);
    });
  });
  port.postMessage({ type: "theme", theme: "unknown" });
  port.postMessage({ type: "theme", theme: "dark" });
  assert.equal(await change, "dark");
  assert.equal(seiko.theme, "dark");
});

test("malformed handshake closes pending calls", async (t) => {
  const { seiko, send } = await open(t);
  const pending = seiko.usage.summary({ period: "today" });
  send({ ...init, v: 2 });
  await assert.rejects(pending, { code: "protocol" });
  await assert.rejects(seiko.ready(), { code: "protocol" });
});

test("correlates concurrent replies and ignores duplicate results", async (t) => {
  const { seiko, port, connect } = await open(t);
  await connect();
  const incoming = [];
  port.on("message", (m) => {
    incoming.push(m);
    if (incoming.length === 2) {
      for (const req of [m, m, incoming[0]])
        port.postMessage({
          type: "result",
          id: req.id,
          value: usage(req.params.period),
        });
    }
  });
  const results = await Promise.all(
    ["today", "30d"].map((period) => seiko.usage.summary({ period })),
  );
  assert.deepEqual(results, [usage("today"), usage("30d")]);
  assert.deepEqual(
    incoming,
    ["today", "30d"].map((period, i) => ({
      type: "call",
      id: String(i + 1),
      method: "usage.summary",
      params: { period },
    })),
  );
});

test("forwards approved errors and detects invalid parameters or mismatched replies", async (t) => {
  const { seiko, port, connect } = await open(t);
  await connect();
  await assert.rejects(seiko.usage.summary({ period: "all" }), {
    code: "invalid_params",
  });
  await assert.rejects(
    seiko.usage.summary({ period: "7d" }, { timeoutMs: 0 }),
    { code: "invalid_params" },
  );
  const error = { code: "forbidden", message: "需要授权" };
  const replies = [
    { error },
    { value: usage("today") },
    { value: { ...usage("7d"), costUSD: 10 } },
    { value: { ...usage("7d"), costUSD: 0, costAccess: true, priced: 1 } },
  ];
  port.on("message", (m) =>
    port.postMessage({ type: "result", id: m.id, ...replies.shift() }),
  );
  const query = () => seiko.usage.summary({ period: "7d" });
  await assert.rejects(query(), error);
  await assert.rejects(query(), { code: "protocol" });
  await assert.rejects(query(), { code: "protocol" });
  assert.equal((await query()).costUSD, 0);
});

test("aborting and timing out a call cancels it once; late data cannot complete another", async (t) => {
  const { seiko, port, connect, next } = await open(t);
  const first = new AbortController();
  const queued = seiko.usage.summary(
    { period: "today" },
    { signal: first.signal },
  );
  first.abort();
  await assert.rejects(queued, { code: "canceled" });
  await connect();
  const ctrl = new AbortController();
  const sent = next();
  const req = seiko.usage.summary({ period: "7d" }, { signal: ctrl.signal });
  const m = await sent;
  assert.equal(m.params.period, "7d");
  const cancel = next();
  ctrl.abort();
  await assert.rejects(req, { code: "canceled" });
  assert.deepEqual(await cancel, { type: "cancel", id: m.id });
  port.postMessage({ type: "result", id: m.id, value: usage("7d") });
  const expired = new Promise((resolve) =>
    port.on("message", (m) => {
      if (m.type === "cancel") resolve(m);
    }),
  );
  await assert.rejects(
    seiko.usage.summary({ period: "7d" }, { timeoutMs: 5 }),
    { code: "timeout" },
  );
  assert.notEqual((await expired).id, m.id);
});

test("the host can shut down all queries, and cleanup is idempotent", async (t) => {
  const { seiko, port, connect } = await open(t);
  await connect();
  const req = seiko.usage.summary({ period: "7d" });
  port.postMessage({ type: "close" });
  await assert.rejects(req, { code: "closed" });
  seiko.dispose();
  await assert.rejects(seiko.ready(), { code: "closed" });
  await assert.rejects(seiko.usage.summary({ period: "7d" }), {
    code: "closed",
  });
  assert.throws(() => seiko.theme, { code: "closed" });
});

test("hiding an uninitialized page releases its handshake", async (t) => {
  const { seiko } = await open(t);
  const waiting = seiko.ready();
  window.dispatchEvent(new Event("pagehide"));
  await assert.rejects(waiting, { code: "closed" });
});

test("a dedicated native page receives its port from its own window", async (t) => {
  const { seiko, connect } = await open(t);
  window.parent = window;
  await connect();
  assert.equal(seiko.host.name, "SeikoGW");
});
