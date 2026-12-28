import { once } from "node:events";
import { createServer } from "node:http";
import { randomUUID } from "node:crypto";

// A local Chat Completions fixture. Only the model is simulated: the OpenAI
// client, its retry logic, the tool execution and the trace exporter are real.
export async function startModel() {
  let throttled = false;
  const server = createServer(async (req, res) => {
    res.setHeader("Content-Type", "application/json");
    if (req.method !== "POST" || req.url !== "/v1/chat/completions" ||
        req.headers.authorization !== "Bearer dummy-local-review-key") {
      res.writeHead(404).end();
      return;
    }
    try {
      let body = "";
      for await (const chunk of req) {
        body += chunk;
        if (body.length > 16_384) throw new Error();
      }
      const { messages, tools, model } = JSON.parse(body);
      const revision = Number(/^Review revision (\d+) /.exec(messages[0].content)?.[1]);
      const final = messages.at(-1).role === "tool";
      if (![42, 43, 44, 45].includes(revision) || model !== "demo-mini") throw new Error();
      if (revision === 44 && !throttled) {
        throttled = true;
        res.writeHead(429, { "retry-after-ms": "20" }).end(JSON.stringify({
          error: { message: "private-demo-rate-limit", type: "rate_limit_error" }
        }));
        return;
      }

      const id = "call_" + revision;
      if (!final && tools[0].function.name !== "read_diff") throw new Error();
      if (final && messages.at(-1).tool_call_id !== id) throw new Error();
      const message = final ? {
        role: "assistant",
        content: messages.at(-1).content.includes("/ (n - 1)")
          ? "REQUEST_CHANGES: Division by zero when n equals one." : "APPROVE"
      } : {
        role: "assistant", content: null,
        tool_calls: [{
          id, type: "function",
          function: { name: "read_diff", arguments: JSON.stringify({ revision }) }
        }]
      };
      res.end(JSON.stringify({
        id: "chatcmpl-" + randomUUID(),
        object: "chat.completion",
        created: Math.floor(Date.now() / 1000),
        model,
        choices: [{ index: 0, message, finish_reason: final ? "stop" : "tool_calls" }],
        usage: final && revision === 45 ? undefined : {
          prompt_tokens: final ? 200 : 100,
          completion_tokens: final ? 40 : 20,
          total_tokens: final ? 240 : 120,
          prompt_tokens_details: { cached_tokens: final ? 100 : 10 },
          completion_tokens_details: { reasoning_tokens: final ? 10 : 5 }
        }
      }));
    } catch {
      res.writeHead(400).end();
    }
  });
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  const address = server.address();
  if (!address || typeof address === "string") throw new Error("Expected a TCP address");
  return { baseURL: `http://127.0.0.1:${address.port}/v1`, close: () => server.close() };
}
