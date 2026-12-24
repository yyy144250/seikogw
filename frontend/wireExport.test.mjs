import test from "node:test";
import assert from "node:assert/strict";
import { exportTrace } from "./wireExport.ts";

test("only allowlisted evidence leaves the request view", () => {
  const step = {
    Protocol: "/v1/responses",
    Effort: "high",
    Status: 405,
    Account: "private",
  };
  const raw = exportTrace({
    Inbound: "high",
    ID: "private",
    Attempts: [
      step,
      {
        ...step,
        Effort: "private",
        Protocol: "/v1/chat/completions",
        Status: 200,
        Fallback: true,
      },
    ],
  });
  assert.ok(!raw.includes("private"));
  assert.equal(JSON.parse(raw).Attempts[1].Effort, "other");
  assert.throws(() =>
    exportTrace({ Attempts: [{ ...step, Protocol: "/private" }] }),
  );
  assert.throws(() =>
    exportTrace({ Attempts: [{ ...step, Status: "private" }] }),
  );
});
