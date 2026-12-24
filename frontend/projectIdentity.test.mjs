import test from "node:test";
import assert from "node:assert/strict";
import { projectKey, projectLink, projectSource } from "./projectIdentity.ts";
test("only verified identities group, and shared revisions cannot be unlinked", () => {
  const row = { Project: "same", Task: { ID: "a" }, LauncherRevision: "l" };
  assert.equal(projectKey(row), "");
  assert.equal(projectLink(row), undefined);
  const old = { ...row, ProjectSource: "legacy" };
  assert.equal(projectKey(old), "");
  assert.match(projectSource(old), /旧任务/);
  assert.equal(projectLink(old), "a");
  const linked = {
    ...row,
    Project: "same / 123456789abc",
    ProjectID: "123456789abc",
    ProjectSource: "launcher",
  };
  assert.equal(projectKey(linked), linked.Project);
  assert.equal(projectLink(linked), "launcher:l");
  assert.equal(projectLink({ ...linked, ProjectSource: "task" }), "a");
});
