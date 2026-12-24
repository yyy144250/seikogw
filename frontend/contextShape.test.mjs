import { previous, diff } from "./contextShape.ts";
import test from "node:test";
import assert from "node:assert/strict";
test("select only an unambiguous earlier request in the same scope", () => {
  const a = { Session: "s", At: 2, Task: { ID: "a" }, Client: "cli" };
  const current = { ...a, At: 6 };
  assert.equal(
    previous(
      [
        a,
        { ...a, At: 1 },
        ...["Session", "Task", "Client", "OriginDevice"].map((k) => ({
          ...a,
          [k]: "other",
          At: 4,
        })),
      ],
      current,
    ),
    a,
  );
  assert.equal(previous([a, { ...a }], current), undefined);
  assert.equal(previous([{ At: 1 }], { At: 2 }), undefined);
  assert.equal(diff(0, 4), "+4");
  assert.equal(diff(undefined, 4), "—");
});
