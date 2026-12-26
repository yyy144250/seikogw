import test from "node:test";
import assert from "node:assert/strict";
import { contextChange, targetChange } from "./contextMetrics.ts";
import {
  checkHint,
  checkRows,
  excludedReasons,
  hasMarker,
  runCheck,
  readWatch,
} from "./costCheck.ts";

const ready = {
  State: "ready",
  CutAt: 145,
  Snapshot: 8,
  Latest: 12,
  Before: {
    Samples: 3,
    MeanInput: 2048,
    MeanResultBytes: 320,
    CacheRatio: null,
    MeanCost: null,
  },
  After: {
    Samples: 1,
    MeanInput: 900,
    MeanResultBytes: 0,
    CacheRatio: 0,
    MeanCost: 0,
  },
};
const money = (n) => "$" + n;

test("重新打开复查只读，清除时使用对应会话的原始时间戳，不能覆盖已有标记", async () => {
  const calls = [];
  const api = {
    CostCheck: async (...args) => {
      calls.push(["read", ...args]);
      return ready;
    },
    StartCostCheck: async (...args) => {
      calls.push(["start", ...args]);
      return ready;
    },
    ClearCostCheck: async (...args) => {
      calls.push(["clear", ...args]);
    },
  };
  const check = await runCheck(api, "a", "read", null);
  assert.equal(check, ready);
  for (const State of ["ready", "waiting", "changed"]) {
    await assert.rejects(runCheck(api, "a", "start", { ...check, State }));
  }
  assert.equal(await runCheck(api, "a", "clear", check), null);
  await assert.rejects(runCheck(api, "a", "clear", null));
  assert.equal(await runCheck(api, "a", "start", null), ready);
  assert.deepEqual(calls, [
    ["read", "a"],
    ["clear", "a", 145],
    ["start", "a"],
  ]);
});

test("没有可用基准时不视为已保存，可以再次开始，遇到冲突不擅自清除", async () => {
  const empty = { State: "unavailable" };
  assert.equal(hasMarker(empty), false);
  assert.equal(hasMarker(null), false);
  assert.match(checkHint(empty), /未保存标记/);
  const waiting = { ...ready, State: "waiting" };
  const api = {
    StartCostCheck: async () => waiting,
    ClearCostCheck: async () => {
      throw Error("stale");
    },
  };
  assert.equal(await runCheck(api, "a", "start", empty), waiting);
  assert.match(checkHint(waiting), /普通请求后刷新/);
  assert.match(checkHint({ State: "changed" }), /归属.*清除/);
  await assert.rejects(runCheck(api, "a", "clear", waiting), /stale/);
});

test("历史变化、样本不足与刚开始都不展示前后数值", () => {
  for (const State of ["waiting", "changed", "unavailable"]) {
    assert.deepEqual(checkRows({ ...ready, State }, money), []);
  }
  assert.deepEqual(checkRows({ ...ready, After: { Samples: 0 } }, money), []);
  assert.deepEqual(checkRows({ ...ready, Before: { Samples: 0 } }, money), []);
});

test("展示实测平均输入变化和排除原因，不把几次变化外推为省钱", () => {
  assert.match(checkHint(ready), /减少.*Token.*无法/);
  assert.match(checkHint({ ...ready, After: ready.Before }), /持平/);
  assert.match(
    checkHint({ ...ready, Before: ready.After, After: ready.Before }),
    /增加/,
  );
  const msg = excludedReasons({
    Excluded: 3,
    ExcludedBy: { Timing: 1, Conditions: 2, Evidence: 0, Purpose: 0 },
  });
  assert.match(msg, /时间重叠.*1 次.*条件不同 2 次/);
  assert.doesNotMatch(msg, /0 次/);
});

test("真实零与未知分别展示，缓存使用汇总占比，不推算节省金额", () => {
  const rows = checkRows(ready, money);
  assert.deepEqual([rows[1].before, rows[1].after], ["320", "0"]);
  assert.deepEqual([rows[2].before, rows[2].after], ["未知", "0.0%"]);
  assert.deepEqual([rows[3].before, rows[3].after], ["未知", "$0"]);
  assert.deepEqual(rows[1].bars, [1, 0]);
  assert.equal(rows[2].bars, null);
  assert.equal(rows[3].bars, null);
  const before = { ...ready.Before, CacheRatio: 0.156, MeanResultBytes: null };
  const known = checkRows({ ...ready, Before: before }, money);
  assert.deepEqual(known[2].bars, [0.156, 0]);
  assert.equal(known[2].before, "15.6%");
  assert.equal(known[1].before, "未知");
});

test("原生登录无账号时只呈现输入和工具体积，不读取估算费用", () => {
  const limited = { ...ready, Limited: true };
  const rows = checkRows(limited, () => assert.fail("不应格式化金额"));
  assert.equal(rows.length, 2);
  assert.match(rows[0].label, /输入/);
  assert.match(rows[1].label, /工具/);
  assert.doesNotMatch(
    JSON.stringify(rows) + checkHint(limited),
    /缓存|费用|同账号|已优化/,
  );
});

const comparison = {
  ...ready,
  Before: {
    ...ready.Before,
    Samples: 3,
    Context: {
      Instructions: 1,
      Tools: 6,
      Messages: 9,
      Results: 300,
      Other: 0,
      Total: 316,
    },
  },
  After: {
    ...ready.After,
    Samples: 2,
    Context: {
      Instructions: 1,
      Tools: 4,
      Messages: 8,
      Results: 0,
      Other: 0,
      Total: 13,
    },
  },
};

test("上下文按各组请求数分别求平均，差值先计算再四舍五入", () => {
  const { rows, summary } = contextChange(comparison);
  assert.deepEqual(
    rows.map(({ key, before, after, change }) => [key, before, after, change]),
    [
      ["Instructions", "0.3", "0.5", "+0.2"],
      ["Tools", "2", "2", "0"],
      ["Messages", "3", "4", "+1"],
      ["Results", "100", "0", "-100"],
      ["Other", "0", "0", "0"],
      ["Total", "105.3", "6.5", "-98.8"],
    ],
  );
  assert.match(summary, /减少 98.8 字节/);
  const after = {
    ...comparison.Before,
    Context: { ...comparison.Before.Context, Instructions: 2, Total: 317 },
  };
  // 2/3 - 1/3 rounds to 0.3, while subtracting 0.7 - 0.3 gives 0.4.
  const fractional = contextChange({ ...comparison, After: after });
  assert.equal(fractional.rows[0].change, "+0.3");
  assert.match(fractional.summary, /增加 0.3 字节/);
  assert.match(
    contextChange({ ...comparison, Before: comparison.After }).summary,
    /持平.*0 字节/,
  );
});

test("上下文兼容旧记录，单侧缺失或分项矛盾时保留另一侧的真实零", () => {
  assert.deepEqual(contextChange(ready).rows, []);
  for (const Context of [
    undefined,
    null,
    { ...comparison.Before.Context, Total: 999 },
  ]) {
    const { rows, summary } = contextChange(
      {
        ...comparison,
        Before: { ...comparison.Before, Context },
      },
    );
    assert.match(summary, /调整前缺少/);
    assert.equal(rows[3].before, "未知");
    assert.equal(rows[3].after, "0");
    assert.ok(rows.every((r) => r.change === "—"));
  }
  const other = contextChange({ ...comparison, After: ready.After });
  assert.match(other.summary, /调整后缺少/);
  assert.equal(other.rows[0].after, "未知");
});

test("原生复查显示上下文变化，不读取费用和缓存", () => {
  const more = { ...comparison.After.Context, Total: 13 + 4096, Results: 4096 };
  const report = contextChange(
    {
      ...comparison,
      Limited: true,
      Before: comparison.After,
      After: {
        ...comparison.After,
        Context: more,
        get CacheRatio() {
          assert.fail();
        },
        get MeanCost() {
          assert.fail();
        },
      },
    },
  );
  assert.match(report.summary, /增加 2 KiB/);
  assert.equal(report.rows[3].delta, 2048);
});

test("复查未就绪或任一侧没有样本时不比较上下文", () => {
  for (const State of ["waiting", "changed", "unavailable"]) {
    assert.equal(contextChange({ ...comparison, State }), undefined);
  }
  for (const side of ["Before", "After"]) {
    assert.equal(
      contextChange({ ...comparison, [side]: { Samples: 0 } }),
      undefined,
    );
  }
});

test("旧分类的复查标记明确提示重新开始", () => {
  const After = { Excluded: 1, ExcludedBy: { Classification: 1 } };
  assert.match(checkHint({ ...ready, State: "waiting", After }), /清除标记.*新版网关/);
  assert.match(excludedReasons(After), /分类版本不同 1 次/);
});

test("标记时固定跟踪目标，重开或切换建议不能替换原目标", async () => {
  const calls = [];
  const saved = { ...ready, Target: "results" };
  const api = {
    StartContextCheck: async (...args) => {
      calls.push(args);
      return saved;
    },
    CostCheck: async () => saved,
  };
  assert.equal(await runCheck(api, "abc", "start", null, "results"), saved);
  assert.equal(await runCheck(api, "abc", "read", null, "messages"), saved);
  await assert.rejects(runCheck(api, "abc", "start", saved, "messages"));
  assert.deepEqual(calls, [["abc", "results"]]);
  assert.match(
    checkHint({
      ...saved,
      State: "unavailable",
      Before: { LegacyContext: true },
    }),
    /未保存.*旧记录/,
  );
});

test("每次平均体积按两侧各自样本数计算，目标和总量可能反向变化", () => {
  const shape = (Results, Messages) => ({
    Results,
    Messages,
    Tools: 0,
    Instructions: 0,
    Other: 2,
    Total: Results + Messages + 2,
  });
  const check = {
    ...ready,
    Target: "results",
    Before: { ...ready.Before, Context: shape(6144, 100) },
    After: { ...ready.After, Context: shape(0, 10000) },
  };
  assert.match(targetChange(check), /减少 2 KiB.*→ 0 字节/);
  assert.match(targetChange({ ...check, Target: "messages" }), /增加/);
  assert.match(targetChange({ ...check, Target: "tools" }), /持平.*0 字节/);
  assert.match(targetChange({ ...check, Target: "total" }), /增加/);
  assert.equal(targetChange({ ...check, Target: "" }), undefined);
  assert.equal(targetChange({ ...check, State: "waiting" }), undefined);
  for (const change of [
    { Context: null },
    { Samples: 0 },
    { LegacyContext: true },
    { Context: { ...shape(1, 1), Total: 500 } },
  ]) {
    assert.match(
      targetChange({ ...check, After: { ...check.After, ...change } }),
      /不能比较/,
    );
  }
});

test("概览仅读取选中标记，忽略已删除、被重建或换目标的结果", async () => {
  const marker = { Key: "key", CutAt: ready.CutAt, Target: "results" };
  const result = { ...ready, Target: marker.Target };
  const calls = [];
  const read = (value) => readWatch({
    CostCheck: async (key) => { calls.push(key); return value; }
  }, marker);
  assert.equal(await read(null), null);
  assert.equal(await read({ ...result, CutAt: 41 }), null);
  assert.equal(await read({ ...result, Target: "tools" }), null);
  assert.equal(await read(result), result);
  assert.deepEqual(calls, Array(4).fill("key"));
  const old = { Key:"a", CutAt:ready.CutAt };
  assert.equal(await readWatch({ CostCheck: async () => ready },old),ready);
});
