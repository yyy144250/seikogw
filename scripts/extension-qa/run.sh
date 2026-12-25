#!/bin/bash
# macOS only. Run after building the local extension SDK and React example.
set -eu
cd "$(dirname "$0")/../.."
out=$(mktemp -d "${TMPDIR:-/tmp}/seiko-extension.XXXXXXXX")
echo "QA output: $out"
mkdir "$out/home" "$out/plugin"
(cd packages/extension-sdk && npm pack --ignore-scripts --pack-destination "$out/plugin" >/dev/null)
(cd examples/extensions/usage-insights && cp -R src index.html vite.config.ts tsconfig.json package*.json seikogw.extension.json "$out/plugin")
(
 cd "$out/plugin"
 npm install --offline --no-audit --no-fund --ignore-scripts ./seikogw-extension-sdk-0.1.0.tgz
 npm run build
 mv dist "$out/first-build"
 sed -i '' 's/<h1>用量洞察<\/h1>/<h1>我的用量<\/h1>/' src/main.tsx
 npm run build
 mv dist "$out/second"
 mv "$out/first-build" dist
)
# Inject a test entry point only in this build. No hooks in the production app.
cp scripts/extension-qa/main.go.txt "$out/qa_main.go"
node -e 'console.log(JSON.stringify({Replace:{[process.cwd()+"/cmd/seikogw/cli_main.go"]:process.argv[1]}}))' "$out/qa_main.go" > "$out/overlay.json"
go build -overlay "$out/overlay.json" -o "$out/extension-qa" ./cmd/seikogw
HOME="$out/home" "$out/extension-qa" "$out" &
pid=$!
echo "$pid $out/extension-qa" > "$out/instance"
trap 'if kill -0 "$pid" 2>/dev/null; then kill "$pid"; fi; wait "$pid" || true' EXIT
wait "$pid"
trap - EXIT
echo "Screenshots in $out"
