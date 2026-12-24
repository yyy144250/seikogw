import { test } from "node:test";
import assert from "node:assert/strict";
import { launchLabel } from "./launchLabel.ts";
test("separate issue of launch command, observed model and outcome", () => {
  const e = { Revision: "a", Model: "group/dev" };
  assert.match(launchLabel(e), /等待/);
  assert.match(launchLabel({ ...e, Opened: true }), /已请求打开终端，等待/);
  assert.match(
    launchLabel({ ...e, Latest: { Model: e.Model, Outcome: "unknown" } }),
    /一致.*未确认/,
  );
  assert.match(
    launchLabel({ ...e, Latest: { Model: "other", Outcome: "success" } }),
    /不同/,
  );
  assert.doesNotMatch(launchLabel({}), /成功/);
});

test("stream completion alone cannot mask a truncated generation", () => {
  const e = {
    Revision: "a",
    Model: "x",
    Latest: {
      Model: "x",
      Outcome: "failure",
      StreamEnd: "complete",
      Generation: "truncated",
    },
  };
  assert.match(launchLabel(e), /截断/);
});
