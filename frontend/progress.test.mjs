import test from "node:test";
import assert from "node:assert/strict";
import { progressSummary } from "./progress.ts";

test("失败后的普通回复、工具与辅助活动分开，未知或重叠不能推断进展", () => {
  const summary = (Activity, changes) =>
    progressSummary("a", {
      Request: "a",
      Session: "s",
      Snapshot: 5,
      Activity,
      ...changes,
    });
  assert.match(summary({ Replies: 1, Failures: 2 }), /回复正常结束/);
  assert.match(summary({ Tools: 1 }), /工具/);
  assert.match(summary({ Ordinary: 1, Failures: 1 }), /失败或受限/);
  assert.match(summary({ Auxiliary: 1 }), /只看到辅助/);
  assert.match(summary({ Unknown: 1, Auxiliary: 1 }), /用途证据不足/);
  assert.match(summary({ Overlapping: 1 }), /同时进行/);
  assert.match(summary({}), /暂未/);
  assert.match(summary({}, { Session: "" }), /缺少/);
  assert.throws(() => summary({}, { Request: "b" }));
  assert.throws(() => summary({}, { Snapshot: 0 }));
});

test("缺少用途时仍报告实际观察到的结束或工具请求", () => {
  const r = {
    Request: "a",
    Session: "s",
    Snapshot: 4,
    Activity: { UnknownReplies: 1, UnknownTools: 2 },
  };
  assert.match(progressSummary("a", r), /正常结束和工具请求.*用途未知/);
});

test("较早回复正常也保留最近失败，同刻不判定先后", () => {
  const report = {
    Request: "a",
    Session: "s",
    Snapshot: 8,
    Activity: {
      Replies: 1,
      Failures: 1,
      Steps: [
        { Purpose: "ordinary", At: 1, State: "reply" },
        { Purpose: "ordinary", At: 2, State: "failure" },
        { Purpose: "title", At: 3, State: "reply" },
      ],
    },
  };
  assert.match(
    progressSummary("a", report),
    /回复正常结束.*最近发起的一次失败/,
  );
  report.Activity.Steps[0].At = 2;
  assert.doesNotMatch(progressSummary("a", report), /最近/);
});
