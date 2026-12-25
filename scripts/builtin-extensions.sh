#!/bin/sh
# Rebuild reviewed extension sources away from developer installs and .env files.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

sdk=packages/extension-sdk
ui=examples/extensions/usage-insights
for project in "$sdk" "$ui"; do
  mkdir -p "$work/$project/src"
  cp "$project/package.json" "$project/package-lock.json" "$project/tsconfig.json" "$work/$project/"
done
cp "$sdk/src/index.ts" "$sdk/src/usage.ts" "$work/$sdk/src/"
cp "$ui/src/main.tsx" "$ui/src/Report.tsx" "$ui/src/styles.css" "$work/$ui/src/"
cp "$ui/index.html" "$ui/vite.config.ts" "$work/$ui/"
for project in "$sdk" "$ui"; do
  npm --prefix "$work/$project" ci --ignore-scripts --include=dev --no-audit --no-fund \
    --registry=https://registry.npmjs.org --replace-registry-host=always
  npm --prefix "$work/$project" run build
done

# Give bundled copies their own identities. Never reuse approvals of local examples.
node - "$work/out" <<'JS'
const fs = require("node:fs");
const out = process.argv[2];
// The embed root must only contain the tracked placeholder and generated files.
for (const item of fs.readdirSync("frontend/builtins", { withFileTypes: true })) {
  if (item.name === ".gitignore" && item.isFile()) continue;
  if (item.name === "dist" && item.isDirectory()) continue;
  throw Error("Unexpected file in frontend/builtins: " + item.name);
}
for (const name of ["usage-insights", "issue-report"]) {
  const manifest = "seikogw.extension.json";
  const data = JSON.parse(fs.readFileSync(`examples/extensions/${name}/${manifest}`, "utf8"));
  if (data.id !== "example." + name) throw Error("Unexpected extension ID");
  data.id = "seikogw." + name;
  data.author = "SeikoGW";
  fs.mkdirSync(`${out}/${name}`, { recursive: true });
  fs.writeFileSync(`${out}/${name}/${manifest}`, JSON.stringify(data, null, 2) + "\n");
}
JS
cp examples/extensions/issue-report/issue.txt "$work/out/issue-report/"
mv "$work/$ui/dist" "$work/out/usage-insights/dist"

# Publish a fresh tree only after both builds succeeded. Avoid stale hashed chunks.
dest=frontend/builtins/dist
if [ -d "$dest" ]; then mv "$dest" "$work/previous"; fi
if ! mv "$work/out" "$dest"; then
  if [ -d "$work/previous" ]; then mv "$work/previous" "$dest"; fi
  exit 1
fi
