import test from "node:test";
import assert from "node:assert/strict";
import { peerInfo, peerGrant } from "./remoteTask.ts";
test("task links use exact grants, including duplicate model names", () => {
  const ms = ["alpha", "beta"].map((id) => ({
    Name: "demo",
    ID: "peer/" + id + "/api/1/1/demo",
    Source: { Label: id },
  }));
  const statuses = { [ms[0].ID]: "ready", [ms[1].ID]: "revoked" };
  assert.equal(peerGrant("api/1/1/demo"), "");
  assert.equal(peerInfo(ms[0].ID, ms, statuses).ready, true);
  assert.equal(peerInfo(ms[1].ID, ms, statuses).ready, false);
  assert.equal(peerInfo(ms[1].ID, ms, statuses).source, "beta");
  assert.equal(peerInfo(ms[0].ID, [], statuses).ready, false);
  assert.equal(peerInfo(ms[0].ID, [], statuses).name, "demo");
  assert.equal(peerInfo(ms[0].ID, ms, {}).ready, false);
  ms[0].Hidden = true;
  assert.equal(peerInfo(ms[0].ID, ms, statuses).ready, false);
});
import { isDemo } from "./remoteTask.ts";
test("only reserved remote grants enable fixed test requests", () => {
  assert.equal(isDemo("peer/a/test/0/0/seiko-check"), true);
  assert.equal(isDemo("peer/a/api/1/1/seiko-check"), false);
  assert.equal(isDemo("api/1/1/test/0/0/seiko-check"), false);
});
