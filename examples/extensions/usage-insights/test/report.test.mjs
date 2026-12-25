import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
import { Script } from "node:vm";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { Report } from "../.test/Report.js";

const empty = {
  period: "today",
  from: 10000,
  until: 15000,
  requests: 0,
  success: 0,
  failed: 0,
  canceled: 0,
  unconfirmed: 0,
  known: 0,
  input: null,
  output: null,
  cached: null,
  cacheReported: 0,
  subscription: 0,
  priced: 0,
  costAccess: true,
  costUSD: null,
};

function view(fields = {}) {
  return renderToStaticMarkup(
    createElement(Report, { data: { ...empty, ...fields } }),
  );
}

test("dist is one self-contained local script and one stylesheet", () => {
  const manifest = JSON.parse(readFileSync("seikogw.extension.json", "utf8"));
  const [page] = manifest.contributes.pages;
  assert.equal(manifest.contributes.commands[0].page, page.id);
  const html = readFileSync(page.entry, "utf8");
  const [js, css] = readdirSync("dist/assets").sort();
  assert.deepEqual(readdirSync("dist/assets").sort(), [js, css]);
  assert.match(js, /^index-[\w-]+\.js$/);
  assert.match(css, /^style-[\w-]+\.css$/);
  assert.ok(html.includes('src="./assets/' + js + '"'));
  assert.ok(html.includes('href="./assets/' + css + '"'));
  assert.doesNotMatch(html, /modulepreload|https?:|data:/);
  const script = readFileSync("dist/assets/" + js, "utf8");
  // Compile only, checking for external ES module syntax.
  new Script(script);
  assert.doesNotMatch(script, /\bimport\s*\(/);
  assert.doesNotMatch(
    readFileSync("dist/assets/" + css, "utf8"),
    /@import|url\(/i,
  );
});

test("empty time windows offer a next step without reporting zero coverage", () => {
  const html = view();
  assert.match(html, /此时段暂无请求/);
  assert.doesNotMatch(html, /计量覆盖|NaN|已计价小计/);
});

test("usage can be absent, reported zero, or partial", () => {
  const sample = { requests: 2, success: 2 };
  const absent = view(sample);
  assert.match(absent, /已报告 Token<\/h2><strong>未报告/);
  assert.match(absent, /暂无计价/);
  const zero = view({
    ...sample,
    known: 1,
    input: 0,
    output: 0,
    priced: 1,
    costUSD: 0,
  });
  assert.match(zero, /已报告 Token<\/h2><strong>0/);
  assert.match(zero, /其中缓存读取<\/dt><dd>未报告/);
  assert.match(zero, /\$0\.00/);
  assert.doesNotMatch(zero, /NaN|Infinity/);
  assert.match(
    view({ ...sample, priced: 1, costUSD: 0.0000001 }),
    /低于 \$0\.000001/,
  );
});

test("no amount is rendered without the grant", () => {
  const html = view({
    requests: 1,
    success: 1,
    priced: 1,
    costAccess: false,
    costUSD: 7,
  });
  assert.match(html, /金额未授权/);
  assert.doesNotMatch(html, /\$/);
  assert.match(html, /已计价<\/dt><dd>1 次/);
});

test("cache is a subset of input and requests have separate outcomes and billing", () => {
  const html = view({
    requests: 10,
    success: 4,
    failed: 3,
    canceled: 1,
    unconfirmed: 2,
    known: 5,
    input: 800,
    output: 200,
    cached: 300,
    cacheReported: 3,
    priced: 2,
    subscription: 7,
    costUSD: 0.0068,
  });
  assert.match(html, /已报告 Token<\/h2><strong>1,000/);
  assert.match(html, /计量覆盖 5 \/ 10 条/);
  assert.match(html, /3 条报告缓存读取/);
  assert.match(html, /\$0\.0068/);
  assert.match(html, /其他未计价<\/dt><dd>1 次/);
  assert.match(html, /取消<\/dt><dd>1/);
  assert.match(html, /未确认<\/dt><dd>2/);
  assert.match(html, /失败<\/dt><dd>3/);
  assert.match(html, /完成<\/dt><dd>4/);
});
