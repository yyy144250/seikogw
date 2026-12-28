import assert from "node:assert/strict";
import OpenAI from "openai";
import { createTracer } from "@seiko/trace";
import { startModel } from "./mock.js";

// This executable must never use real model credentials, custom headers or endpoints.
for (const key of Object.keys(process.env)) {
  if (key.startsWith("OPENAI_")) delete process.env[key];
}

const tracer = createTracer({ app: "review-agent", environment: "demo" });
const mock = await startModel();
const client = new OpenAI({
  baseURL: mock.baseURL,
  apiKey: "dummy-local-review-key",
  maxRetries: 1,
  timeout: 3000,
  fetch: tracer.openaiFetch()
});

const readDiff = {
  name: "read_diff",
  description: "Return the code change for this revision.",
  parameters: {
    type: "object",
    properties: { revision: { type: "integer" } },
    required: ["revision"],
    additionalProperties: false
  }
};
class MissingChange extends Error {}

// The tool only accesses these revisions, never the user's repository.
const changes = new Map([
  [42, { before: "return total / n;", after: "return total / (n - 1);" }],
  [44, { before: "return sum / n;", after: "return sum / (n - 1);" }],
  [45, { before: "return total / n;", after: "return n ? total / n : 0;" }]
]);

function review(name: string, revision: number) {
  return tracer.trace(name, async run => {
    const prompt = `Review revision ${revision} for the private-demo-project. Read the diff first.`;
    const user = { role: "user", content: prompt } as const;
    const plan = await tracer.span("plan", async () => client.chat.completions.create({
      model: "demo-mini",
      messages: [user],
      tools: [{ type: "function", function: readDiff }]
    }));
    const assistant = plan.choices[0].message;
    const call = assistant.tool_calls?.[0];
    if (call?.type !== "function" || call.function.name !== readDiff.name || assistant.tool_calls?.length !== 1) {
      throw new Error("Expected one read_diff call");
    }

    let diff: string;
    try {
      diff = await tracer.tool(readDiff.name, async () => {
        const args = JSON.parse(call.function.arguments);
        if (args.revision !== revision) throw new Error("Unexpected revision");
        const change = changes.get(args.revision);
        if (!change) throw new MissingChange("private-demo-change unavailable");
        return `- ${change.before}\n+ ${change.after}`;
      });
    } catch (error) {
      if (!(error instanceof MissingChange)) throw error;
      run.setStatus("error");
      return { traceId: run.traceId, verdict: "unavailable" };
    }

    const result = await tracer.span("summarize", async () => client.chat.completions.create({
      model: "demo-mini",
      messages: [user, assistant, { role: "tool", tool_call_id: call.id, content: diff }]
    }));
    const verdict = await tracer.span("decide", async () => {
      const answer = result.choices[0].message.content;
      if (answer?.startsWith("REQUEST_CHANGES:")) return "changes requested";
      if (answer === "APPROVE") return "approved";
      return "invalid review";
    });
    // A useful review can reject the patch and still complete successfully.
    run.setStatus(verdict === "invalid review" ? "error" : "ok");
    return { traceId: run.traceId, verdict };
  });
}

try {
  const reviews = await Promise.all([
    review("review", 42),             // complete
    review("review", 43),             // missing revision
    review("review-incomplete", 44),  // first request returns 429
    review("review-incomplete", 45)   // final response omits usage
  ]);
  assert.deepEqual(reviews.map(r => r.verdict),
    ["changes requested", "unavailable", "changes requested", "approved"]);
  for (const { traceId, verdict } of reviews) console.log(traceId, verdict);
  assert.deepEqual(await tracer.flush(), { sent: 4, failed: 0, dropped: 0 },
    "Expected four deliveries. Check the demo collector, endpoint and token.");
} finally {
  mock.close();
}
