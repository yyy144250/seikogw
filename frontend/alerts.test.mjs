import { test } from "node:test";
import assert from "node:assert/strict";
import { activeAlerts } from "./alerts.ts";
test("alerts respect expiry, categories, per-key cooldown and silence", () => {
  const now = 900000;
  const alerts = [
    { Key: "old", At: 1 },
    { Key: "live", Category: "wait", At: 2 },
    { Key: "a", Category: "limit", At: now - 10 },
    { Key: "b", Category: "auth", At: now },
  ];
  const muted = new Map([["b", now + 1]]);
  assert.deepEqual(
    activeAlerts(alerts, { disabled: ["limit"] }, now, muted).map((a) => a.Key),
    ["live"],
  );
  assert.deepEqual(
    activeAlerts(alerts, {}, now + 1, muted).map((a) => a.Key),
    ["b", "a", "live"],
  );
  assert.equal(activeAlerts(alerts, { silent: true }, now, muted).length, 0);
});
import { alertSnapshot } from "./alerts.ts";
test("a rolling burst expires even without any new requests", () => {
  const page = { Snapshot: 3, Expires: 100, Items: [] };
  assert.equal(alertSnapshot(page, 99), 3);
  assert.equal(alertSnapshot(page, 100), 0);
});
