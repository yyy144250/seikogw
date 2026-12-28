import type { ModelHandle } from "./index.js";
import { failure, type Status } from "./wire.js";

interface Attempt {
  handle: ModelHandle;
  end(status: Status): void;
}

const limit = 1024 * 1024;

// Providers sometimes include a placeholder zero and an actual counter under
// another spelling. Match the gateway's maximum, bounded by its parent total.
function split(total: number, ...values: unknown[]) {
  const counts = values.filter((n): n is number =>
    typeof n === "number" && Number.isSafeInteger(n) && n >= 0);
  if (counts.length && Number.isSafeInteger(total)) return Math.min(total, Math.max(...counts));
}

// The OpenAI client sends JSON strings. Do not consume Request bodies or record arbitrary URLs.
function operation(input: RequestInfo | URL, init?: RequestInit) {
  let path: string;
  try {
    const method = init?.method ?? (input instanceof Request ? input.method : "GET");
    if (method.toUpperCase() !== "POST") return;
    path = new URL(input instanceof Request ? input.url : input).pathname;
  } catch { return; }
  const match = path.match(/\/(chat\/completions|responses)\/?$/);
  if (!match) return;
  const name = "openai." + match[1].replace("/", ".");
  // Missing model means a dropped span, so reports cannot silently undercount costs.
  let model = "";
  if (typeof init?.body === "string" && init.body.length <= limit) {
    try { model = JSON.parse(init.body).model; } catch { /* fetch handles malformed input */ }
  }
  return { name, model };
}

// Parse only complete JSON bodies or complete OpenAI SSE events. A size bound also
// applies when an upstream never emits a newline. The actual byte stream is untouched.
function observe(attempt: Attempt, streaming: boolean, chat: boolean) {
  const decoder = new TextDecoder();
  let pending = "";
  let oversized = false;
  let status: Status = "unknown";

  function parse(text: string) {
    if (text === "[DONE]") {
      if (chat && status === "unknown") status = "ok";
      return;
    }
    try {
      const event = JSON.parse(text);
      const data = event.response ?? event;
      const usage = data.usage;
      if (usage) {
        // Never pair an input from one schema with an output from another.
        const responses = usage.input_tokens != null;
        const input = responses ? usage.input_tokens : usage.prompt_tokens;
        const output = responses ? usage.output_tokens : usage.completion_tokens;
        attempt.handle.setUsage({
          input, output,
          cached: split(input, usage.input_tokens_details?.cached_tokens,
            usage.prompt_tokens_details?.cached_tokens, usage.prompt_cache_hit_tokens),
          reasoning: split(output, usage.output_tokens_details?.reasoning_tokens,
            usage.completion_tokens_details?.reasoning_tokens)
        });
      }
      if (data.error || event.type === "error" || event.type === "response.failed" || event.type === "response.incomplete"
          || data.status === "failed" || data.status === "incomplete") {
        status = "error";
      } else if (status !== "error" && (data.status === "cancelled" || data.status === "canceled")) {
        status = "canceled";
      } else if (status === "unknown" && (!chat && (data.status === "completed" || event.type === "response.completed")
        || (chat && !streaming && Array.isArray(data.choices)))) {
        status = "ok";
      }
    } catch { /* Invalid telemetry must not change the client's parsing or errors. */ }
  }

  let event = "";
  let afterCR = false;
  // Dispatch only on a blank line. A partial final event is not proof of completion.
  function line() {
    if (!pending && !oversized) {
      if (event) parse(event.trim());
      event = "";
    } else if (pending.startsWith("data:") && !oversized) {
      event += pending.slice(5) + "\n";
    }
    pending = "";
  }

  function append(text: string) {
    if (!streaming) {
      if (pending.length + text.length > limit) oversized = true;
      if (!oversized) pending += text;
      return;
    }
    let offset = 0;
    for (let i = 0; i < text.length; i++) {
      const char = text[i];
      const skipLF = afterCR && char === "\n";
      afterCR = char === "\r";
      if (skipLF) { offset = i + 1; continue; }
      if (char !== "\r" && char !== "\n") continue;
      if (event.length + pending.length + i - offset > limit) oversized = true;
      if (!oversized) pending += text.slice(offset, i);
      line();
      offset = i + 1;
    }
    if (event.length + pending.length + text.length - offset > limit) oversized = true;
    if (!oversized) pending += text.slice(offset);
  }

  return {
    chunk(bytes: Uint8Array) { append(decoder.decode(bytes, {stream: true})); },
    finish(canceled = false) {
      append(decoder.decode());
      if (!streaming && !oversized && !canceled) parse(pending);
      pending = "";
      attempt.end(canceled && status === "unknown" ? "canceled" : status);
    }
  };
}

// Read on demand instead of cloning: cloning can silently buffer an entire stream on
// the slower branch, and a second reader can prevent the client from canceling it.
function observeResponse(response: Response, attempt: Attempt, chat: boolean): Response {
  const requestId = response.headers.get("X-Seiko-Request-ID");
  if (requestId) attempt.handle.setRequestId(requestId);
  if (!response.ok || !response.body) {
    attempt.end(response.ok ? "unknown" : "error");
    return response;
  }

  const streaming = response.headers.get("content-type")?.toLowerCase().includes("text/event-stream");
  const observer = observe(attempt, !!streaming, chat);
  const reader = response.body.getReader();
  const stream = new ReadableStream<Uint8Array>({
    async pull(controller) {
      try {
        const { done, value } = await reader.read();
        if (done) {
          observer.finish();
          controller.close();
        } else {
          observer.chunk(value);
          controller.enqueue(value);
        }
      } catch (error) {
        attempt.end(failure(error));
        controller.error(error);
      }
    },
    cancel(reason) {
      observer.finish(true);
      return reader.cancel(reason);
    }
  }, {highWaterMark: 0});
  const result = new Response(stream, response);
  return Object.defineProperties(result, {
    url: {value: response.url},
    redirected: {value: response.redirected},
    type: {value: response.type}
  });
}

export function instrument(
  base: typeof fetch,
  active: () => boolean,
  begin: (name: string, model: string) => Attempt | undefined
): typeof fetch {
  return async (input, init) => {
    if (!active()) return base(input, init);
    const op = operation(input, init);
    const attempt = op && begin(op.name, op.model);
    if (!attempt) return base(input, init);
    try {
      return observeResponse(await base(input, init), attempt, op.name === "openai.chat.completions");
    } catch (error) {
      attempt.end(init?.signal?.aborted ? "canceled" : failure(error));
      throw error;
    }
  };
}
