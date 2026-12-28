import assert from "node:assert/strict";
import { once } from "node:events";
import { createServer } from "node:http";
import test from "node:test";
import { setImmediate } from "node:timers/promises";
import { createTracer } from "@seiko/trace";

const config = {app: "review-agent", environment: "test", token: "b".repeat(64)};
const info = {model: "demo-mini", provider: "openai"};
const requestId = "94c4417a-d564-441c-b102-4f41415edc65";

async function setup(t, reply = res => res.writeHead(201).end()) {
  const runs = [];
  const server = createServer(async (req, res) => {
    assert.equal(req.method, "POST");
    assert.equal(req.url, "/v1/runs");
    assert.equal(req.headers.authorization, "Bearer " + config.token);
    assert.equal(req.headers["content-type"], "application/json");
    let body = "";
    for await (const chunk of req) body += chunk;
    assert.doesNotMatch(body, /confidential|sk-private|b{64}/i);
    runs.push(JSON.parse(body));
    reply(res);
  });
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  t.after(() => {
    server.close();
    server.closeAllConnections();
  });
  const endpoint = "http://127.0.0.1:" + server.address().port;
  const tracer = createTracer({...config, endpoint});
  return {tracer, runs, server};
}

test("credentials are restricted to loopback origins", () => {
  for (const endpoint of ["https://example.org", "http://127.0.0.1@host", "http://127.0.0.1/remote",
    "http://127.0.0.1?session=1", "file:///tmp/trace"]) {
    assert.throws(() => createTracer({...config, endpoint}), /loopback/);
  }
  assert.throws(() => createTracer({...config, token: "sk-private"}), /SEIKO_TRACE_TOKEN/);
  assert.throws(() => createTracer({...config, app: "bad scope"}), /Invalid/);
});

test("parallel branches and concurrent runs preserve identity and parentage", async t => {
  const {tracer, runs} = await setup(t);
  assert.equal(await tracer.span("outside", () => 2), 2);
  const ids = await Promise.all(["检查", "publish"].map(name => tracer.trace(name, async run => {
    await Promise.all(["A", "B"].map(branch => tracer.span(name + branch, async () => {
      await setImmediate();
      await tracer.tool(branch, () => "confidential");
    })));
    run.setStatus("ok");
    return run.traceId;
  })));
  assert.deepEqual(await tracer.flush(), {sent: 2, failed: 0, dropped: 0});
  assert.equal(new Set(ids).size, 2);
  for (const run of runs) {
    assert.equal(run.version, 1);
    assert.equal(run.status, "ok");
    assert.match(run.traceId, /^[a-f0-9]{32}$/);
    assert.ok(ids.includes(run.traceId));
    assert.equal(new Set(run.spans.map(s => s.id)).size, 4);
    for (const span of run.spans) {
      assert.match(span.id, /^[a-f0-9]{16}$/);
      assert.ok(span.startMs + span.durationMs <= run.durationMs);
      if (span.kind === "tool") {
        const parent = run.spans.find(s => s.id === span.parentId);
        assert.equal(parent.name, run.name + span.name);
        assert.equal(parent.kind, "step");
      }
    }
  }
});

test("business outcome is independent of child outcome, thrown errors pass through", async t => {
  const {tracer, runs} = await setup(t);
  await tracer.trace("unknown", () => tracer.tool("ok", () => true));
  const error = new Error("confidential");
  await assert.rejects(tracer.trace("failed", run => {
    run.setStatus("ok");
    return tracer.tool("throw", () => { throw error; });
  }), e => e === error);
  await assert.rejects(tracer.trace("abort", () => { throw new DOMException("confidential", "AbortError"); }));
  await tracer.trace("business", run => run.setStatus("error"));
  await tracer.flush();
  const outcomes = Object.fromEntries(runs.map(r => [r.name, r.status]));
  assert.deepEqual(outcomes, {unknown: "unknown", failed: "error", abort: "canceled", business: "error"});
  assert.equal(runs.find(r => r.name === "failed").spans[0].status, "error");
});

test("manual spans whitelist metadata, preserve zero counters and report invalid or excess spans", async t => {
  const {tracer, runs} = await setup(t);
  await tracer.trace("sk-private", () => "confidential");
  await tracer.trace("valid", async () => {
    await tracer.model("first", {...info, private: "confidential"}, span => {
      span.setUsage({input: 5, output: 0, cached: 0, reasoning: 4, prompt: "confidential"});
      span.setRequestId(requestId);
    });
    await tracer.model("second", info, span => {
      span.setUsage({input: -1, output: 0});
      span.setRequestId("confidential");
      span.setStatus("canceled");
    });
    assert.equal(await tracer.tool("/confidential", () => 42), 42);
    await Promise.all(Array.from({length: 256}, () => tracer.span("work", () => 1)));
  });
  assert.deepEqual(await tracer.flush(), {sent: 1, failed: 0, dropped: 1});
  const [first, second] = runs[0].spans;
  assert.deepEqual(first.usage, {input: 5, output: 0, cached: 0});
  assert.equal(first.requestId, requestId);
  assert.equal(second.usage, undefined);
  assert.equal(second.requestId, undefined);
  assert.equal(second.status, "canceled");
  assert.equal(runs[0].dropped, 3);
  assert.equal(runs[0].spans.length, 256);
});

test("bounded in-flight deliveries, no redirects, connection errors never change results", async t => {
  const {tracer, runs, server} = await setup(t, res => res.writeHead(307, {location: "/wrong"}).end());
  await Promise.all(Array.from({length: 19}, () => tracer.trace("work", () => true)));
  assert.deepEqual(await tracer.flush(), {sent: 0, failed: 16, dropped: 3});
  assert.equal(runs.length, 16);
  server.close();
  await once(server, "close");
  assert.equal(await tracer.trace("offline", () => 42), 42);
  assert.deepEqual(await tracer.flush(), {sent: 0, failed: 17, dropped: 3});
});

test("flush terminates even if the collector never responds", {timeout: 4500}, async t => {
  const {tracer} = await setup(t, () => {});
  assert.equal(await tracer.trace("timeout", () => 3), 3);
  assert.deepEqual(await tracer.flush(), {sent: 0, failed: 1, dropped: 0});
});

const chat = "http://127.0.0.1/v1/chat/completions?secret=confidential";
const responses = "http://127.0.0.1/v1/responses";
const init = {
  method: "POST",
  body: JSON.stringify({model: info.model, messages: ["confidential"]}),
  headers: {authorization: "Bearer sk-private"}
};

test("Chat and Responses preserve payload and errors, record one attempt per call", async t => {
  const {tracer, runs} = await setup(t);
  const failure = new Error("confidential");
  const rejected = new Response("confidential", {status: 429});
  const data = {
    status: "completed", output: ["confidential"],
    usage: {input_tokens: 7, output_tokens: 4, input_tokens_details: {cached_tokens: 3},
      output_tokens_details: {reasoning_tokens: 2}}
  };
  const queue = [
    async () => { throw failure; },
    async () => rejected,
    async () => Response.json(data, {headers: {"x-seiko-request-id": requestId}}),
    async () => Response.json({choices: []})
  ];
  const send = tracer.openaiFetch(async (_url, options) => {
    assert.equal(options, init);
    return queue.shift()();
  });
  await tracer.trace("client", async run => {
    await assert.rejects(send(chat, init), e => e === failure);
    assert.equal(await send(chat, init), rejected);
    assert.equal(await rejected.text(), "confidential");
    assert.deepEqual(await (await send(responses, init)).json(), data);
    assert.deepEqual(await (await send(chat, init)).json(), {choices: []});
    run.setStatus("ok");
  });
  await tracer.flush();
  const {spans, status} = runs[0];
  assert.equal(status, "ok");
  assert.deepEqual(spans.map(s => s.status), ["error", "error", "ok", "ok"]);
  assert.ok(spans.every(s => s.kind === "model" && s.model === info.model && s.provider === info.provider));
  assert.equal(spans[2].requestId, requestId);
  assert.deepEqual(spans[2].usage, {input: 7, output: 4, cached: 3, reasoning: 2});
  assert.equal(spans[3].usage, undefined);
});

test("chunk boundaries do not change SSE bytes or lose terminal usage", async t => {
  const {tracer, runs} = await setup(t);
  const samples = [
    [chat, 'data: {"choices":[{"delta":{"content":"机密 confidential"}}]}\r\n\r\n' +
      'data: {"usage":{"prompt_tokens":6,"completion_tokens":1}}\n\ndata: [DONE]\n\n'],
    [responses, 'event: response.completed\ndata: {"type":"response.completed","response":' +
      '{"usage":{"input_tokens":6,"output_tokens":1}}}\n\n']
  ];
  await tracer.trace("stream", async () => {
    for (const [url, text] of samples) {
      const send = tracer.openaiFetch(async () => new Response(new ReadableStream({
        start(controller) {
          for (const byte of Buffer.from(text)) controller.enqueue(Uint8Array.of(byte));
          controller.close();
        }
      }), {headers: {"content-type": "text/event-stream; charset=utf-8"}}));
      assert.equal(await (await send(url, init)).text(), text);
    }
  });
  await tracer.flush();
  assert.equal(runs[0].spans.length, 2);
  for (const span of runs[0].spans) {
    assert.equal(span.status, "ok");
    assert.deepEqual(span.usage, {input: 6, output: 1});
  }
});

test("cancellation reaches the source, truncated streams remain unknown", async t => {
  const {tracer, runs} = await setup(t);
  let reason;
  const headers = {"content-type": "text/event-stream"};
  const stream = new ReadableStream({cancel(value) { reason = value; }});
  await tracer.trace("interrupt", async () => {
    const send = tracer.openaiFetch(async () => new Response(stream, {headers}));
    const res = await send(chat, init);
    await res.body.cancel("confidential");
    assert.equal(reason, "confidential");
    const truncated = tracer.openaiFetch(async () => new Response("data: {}\n\n", {headers}));
    await (await truncated(chat, init)).text();
  });
  await tracer.flush();
  assert.deepEqual(runs[0].spans.map(s => s.status), ["canceled", "unknown"]);
});

test("untracked requests pass through, oversized Chat requests mark the run incomplete", async t => {
  const {tracer, runs} = await setup(t);
  const raw = Response.json({choices: []});
  const send = tracer.openaiFetch(async () => raw);
  assert.equal(await send(chat, init), raw);
  await tracer.trace("boundary", async () => {
    assert.equal(await send("http://127.0.0.1/v1/other", init), raw);
    assert.equal(await send(chat, {...init, body: "x".repeat(1024 * 1024 + 1)}), raw);
  });
  await tracer.flush();
  assert.deepEqual(runs[0].spans, []);
  assert.equal(runs[0].dropped, 1);
});

test("a repeated gateway request counts once, with children linked to the nearest kept parent", async t => {
  const {tracer, runs} = await setup(t);
  const make = (requestId) => async () => Response.json({choices: []}, {
    headers: requestId ? {"x-seiko-request-id": requestId} : {}
  });
  const send = tracer.openaiFetch(make(requestId));
  const alternative = tracer.openaiFetch(make(), "local");
  assert.throws(() => tracer.openaiFetch(make(), "sk-private"), /provider/);
  await tracer.trace("multi", async () => {
    await (await send(chat, init)).text();
    await tracer.span("outer", () => tracer.model("duplicate", info, async span => {
      span.setRequestId(requestId);
      await (await alternative(chat, init)).text();
    }));
  });
  await tracer.flush();
  assert.equal(runs[0].dropped, 1);
  const [primary, outer, other] = runs[0].spans;
  assert.equal(runs[0].spans.length, 3);
  assert.equal(other.parentId, outer.id);
  assert.equal(primary.model, other.model);
  assert.equal(primary.provider, "openai");
  assert.equal(other.provider, "local");
});

test("a Chat sentinel cannot complete a Responses stream, and incomplete wins over DONE", async t => {
  const {tracer, runs} = await setup(t);
  const headers = {"content-type":"text/event-stream"};
  const cases = [
    'data: [DONE]\n\n',
    'data: {"type":"response.incomplete"}\n\ndata: [DONE]\n\n',
    'data: {"type":"response.completed"}\n',
    'data: {"type":"response.completed",\r\ndata: "response":{"usage":{"input_tokens":3,"output_tokens":0}}}\r\n\r\n'
  ];
  await tracer.trace("stream", async () => {
    for (const text of cases) {
      const fetcher = tracer.openaiFetch(async () => new Response(text, {headers}));
      assert.equal(await (await fetcher(responses, init)).text(), text);
    }
  });
  await tracer.flush();
  assert.deepEqual(runs[0].spans.map(s => s.status), ["unknown","error","unknown","ok"]);
  assert.deepEqual(runs[0].spans.at(-1).usage, {input:3,output:0});
});

test("delivery bypasses the process-wide HTTP proxy agent", async t => {
  const {tracer} = await setup(t);
  const {default: http} = await import("node:http");
  const previous = http.globalAgent;
  let intercepted = false;
  try {
    http.globalAgent = new http.Agent();
    http.globalAgent.addRequest = () => { intercepted = true; throw new Error("unexpected routing"); };
    await tracer.trace("local", run => run.setStatus("ok"));
    assert.equal((await tracer.flush()).sent, 1);
    assert.equal(intercepted, false);
  } finally {
    http.globalAgent = previous;
  }
});

test("accidental bearer or write key labels never reach the collector", async t => {
  const {tracer, runs} = await setup(t);
  assert.throws(() => createTracer({...config, app: "review_sk-private"}), /Invalid trace app/);
  await tracer.trace("Bearer sk-private", () => true);
  await tracer.trace("test", async () => {
    await tracer.span(config.token, () => true);
    await tracer.tool("Authorization: Bearer sk-private", () => true);
    await tracer.tool("project_Bearer abc", () => true);
    await tracer.span("review_sk-private", () => true);
  });
  assert.deepEqual(await tracer.flush(), {sent:1,failed:0,dropped:1});
  assert.equal(runs[0].dropped,4);
  assert.deepEqual(runs[0].spans,[]);
});

test("cache and reasoning aliases follow gateway accounting without double counting", async t => {
  const {tracer, runs} = await setup(t);
  await tracer.trace("usage", async () => {
    for (const detail of [
      {prompt_tokens_details:{cached_tokens:0}, prompt_cache_hit_tokens:80,
       output_tokens_details:{reasoning_tokens:0}, completion_tokens_details:{reasoning_tokens:3}},
      {input_tokens_details:{cached_tokens:90}, prompt_cache_hit_tokens:80},
      {prompt_cache_hit_tokens:-1},
      {prompt_cache_hit_tokens:101, completion_tokens_details:{reasoning_tokens:12}}
    ]) {
      const usage = {prompt_tokens:100, completion_tokens:5, ...detail};
      const send = tracer.openaiFetch(async () => Response.json({choices:[],usage}));
      await (await send(chat,init)).json();
    }
  });
  await tracer.flush();
  assert.deepEqual(runs[0].spans.map(s => s.usage), [
    {input:100,output:5,cached:80,reasoning:3},
    {input:100,output:5,cached:90},
    {input:100,output:5},
    {input:100,output:5,cached:100,reasoning:5}
  ]);
});

test("usage pairs cannot mix schemas and explicit cache hits survive", async t => {
  const {tracer, runs} = await setup(t);
  await tracer.trace("usage", async () => {
    for (const usage of [
      {input_tokens:99, prompt_tokens:5, completion_tokens:2},
      {prompt_tokens:5, completion_tokens:2, prompt_cache_hit_tokens:0}
    ]) {
      const send = tracer.openaiFetch(async () => Response.json({choices:[],usage}));
      await (await send(chat,init)).json();
    }
  });
  await tracer.flush();
  assert.equal(runs[0].spans[0].usage,undefined);
  assert.deepEqual(runs[0].spans[1].usage,{input:5,output:2,cached:0});
});
