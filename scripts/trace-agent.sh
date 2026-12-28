#!/bin/sh
# Exercise the published-file layout from two clean installs, never local node_modules.
set -eu
umask 077
cd "$(dirname "$0")/.."
mode=${1:-}
usage() { echo "Usage: scripts/trace-agent.sh [--keep | --send]" >&2; exit 2; }
[ "$#" -le 1 ] || usage
case "$mode" in
  --send) token=${SEIKO_TRACE_TOKEN:?Set SEIKO_TRACE_TOKEN for review-agent/demo} ;;
  --keep|"") ;;
  *) usage ;;
esac
unset SEIKO_TRACE_TOKEN
node -e 'if (Number(process.versions.node.split(".")[0]) < 22) throw Error("Node.js 22+ required")'

work=$(mktemp -d)
pid=
stop_collector() {
  if [ -n "$pid" ]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" || true
    pid=
  fi
}
cleanup() {
  stop_collector
  rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 1' INT TERM HUP

sdk=packages/trace-sdk
agent=examples/review-agent
export npm_config_registry=https://registry.npmjs.org npm_config_replace_registry_host=always
export npm_config_userconfig=/dev/null npm_config_audit=false npm_config_fund=false
for project in "$sdk" "$agent"; do
  mkdir -p "$work/$project/src"
  cp "$project/package.json" "$project/package-lock.json" "$project/tsconfig.json" "$work/$project/"
  cp "$project"/src/*.ts "$work/$project/src/"
done
(
  cd "$work/$sdk"
  npm ci --ignore-scripts --include=dev
  npm run build
  npm pack --ignore-scripts --silent --pack-destination "$work"
)
(
  cd "$work/$agent"
  npm ci --ignore-scripts --include=dev
  npm install --ignore-scripts --include=dev --no-save "$work"/seiko-trace-*.tgz
  test ! -L node_modules/@seiko/trace
  npm run build
)

# Only the dependency installation above may need npm's configured proxy.
unset HTTP_PROXY http_proxy HTTPS_PROXY https_proxy ALL_PROXY all_proxy NODE_USE_ENV_PROXY
if [ "$mode" = --send ]; then
  # The SDK enforces a loopback-only collector and a scoped token.
  SEIKO_TRACE_TOKEN="$token" node "$work/$agent/dist/main.js"
  exit
fi

export SEIKO_TRACE_DB="$work/traces.db"
cli="$work/seiko-trace"
go build -o "$cli" ./cmd/seiko-trace
token=$("$cli" init -app review-agent -env demo)
"$cli" price -app review-agent -env demo -provider openai -model demo-mini -input 2 -cached 1 -output 4
"$cli" serve -addr 127.0.0.1:0 > "$work/endpoint" &
pid=$!
attempt=0
until [ -s "$work/endpoint" ]; do
  attempt=$((attempt+1))
  if [ "$attempt" -ge 100 ] || ! kill -0 "$pid" 2>/dev/null; then
    echo "Collector did not start" >&2
    exit 1
  fi
  sleep 0.05
done
SEIKO_TRACE_ENDPOINT=$(cat "$work/endpoint")
export SEIKO_TRACE_ENDPOINT
SEIKO_TRACE_TOKEN="$token" node "$work/$agent/dist/main.js"
SEIKO_TRACE_TOKEN="$token" node "$agent/verify.mjs" "$cli"
"$cli" report -app review-agent -env demo
"$cli" report -app review-agent -env demo -name review
stop_collector
if [ "$mode" = --keep ]; then
  saved=$(mktemp -d)
  mv "$work"/traces.db* "$saved/"
  printf '\n保留了独立演示数据库。启动桌面端前，在同一终端执行\nexport SEIKO_TRACE_DB="%s/traces.db"\n' "$saved"
fi
