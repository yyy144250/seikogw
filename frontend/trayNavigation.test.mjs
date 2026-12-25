import { test } from "node:test";
import assert from "node:assert/strict";
import { trayDestination } from "./trayNavigation.ts";
test("menu routes to registered pages only", () => {
  const pages = { home: 12, diagnostics: 13, sessions: 15 };
  assert.equal(trayDestination("sessions", pages), 15);
  assert.equal(trayDestination("environment", pages), 13);
  assert.equal(trayDestination("live", pages), 12);
  assert.equal(trayDestination("sessions", {}), undefined);
  assert.equal(trayDestination("constructor", pages), undefined);
});
