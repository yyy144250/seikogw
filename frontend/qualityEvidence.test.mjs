import test from "node:test";
import assert from "node:assert/strict";
import { qualityLabels, points, signalValues } from "./qualityEvidence.ts";
test("quality wording avoids trend claims for sparse or unmatched windows", () => {
  assert.match(qualityLabels.insufficient, /仅展示观察/);
  assert.match(qualityLabels.no_overlap, /无法判断/);
  assert.equal(points(-0.3), "-30 个百分点");
  assert.equal(points(-1e-14), "0 个百分点");
  assert.equal(points(0.12), "+12 个百分点");
});
test("missing measurements, observed zero and raw denominators stay distinct", () => {
  const values = signalValues({
    FirstSamples: 0,
    ToolSamples: 10,
    Omitted: 0,
    NameSamples: 0,
    Fallbacks: 1,
    FallbackSamples: 9,
  });
  assert.equal(values["首段均值"], "—");
  assert.equal(values["返回标识差异"], "—");
  assert.equal(values["工具省略"], "0 / 10");
  assert.equal(values["协议回退"], "1 / 9");
});
