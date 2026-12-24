#!/bin/sh
# Run only the two reviewed snapshots. The comparator itself never executes code.
set -eu
cd "$(dirname "$0")/../.."
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
base=af4c9f94cb6cc607249ea3f0a32c0fd888e09259
fixed=96b4fc763461da24b8b05fee97f63c48d1e8bfa1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git --no-replace-objects show "$fixed:internal/server/stream_format_test.go" > "$tmp/tests"
# The separate deadline test calls a private method absent from the baseline.
sed -e '/^func TestStreamFormatDeadline/,$d' -e '/"time"/d' -e '/"io"/d' "$tmp/tests" > "$tmp/acceptance"
for rev in "$base" "$fixed"; do
  mkdir "$tmp/$rev"
  git --no-replace-objects archive "$rev" internal go.mod go.sum > "$tmp/src.tar"
  tar -xf "$tmp/src.tar" -C "$tmp/$rev"
  cp "$tmp/acceptance" "$tmp/$rev/internal/server/stream_format_test.go"
  # A failing baseline is expected. Both runs need complete JSON evidence.
  status=0
  (cd "$tmp/$rev" && go test -count=1 -json -run '^TestPlanStreamFormat$' ./internal/server) > "$tmp/$rev.jsonl" || status=$?
  if [ "$status" -gt 1 ] || ! grep -q '"Test":"TestPlanStreamFormat/' "$tmp/$rev.jsonl"; then
    head -8 "$tmp/$rev.jsonl" >&2
    exit 2
  fi
done
go build -o "$tmp/seiko-bench" ./cmd/seiko-bench
"$tmp/seiko-bench" "$@" benchmarks/stream-format/suite.json "$tmp/$base.jsonl" "$tmp/$fixed.jsonl"
