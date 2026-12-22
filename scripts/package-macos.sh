#!/bin/sh
# Build the committed revision only. Never package an existing app or user data.
set -eu
cd "$(dirname "$0")/.."
version=${1:-}
if ! printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?$'; then
  echo "Usage: make package-macos VERSION=v0.1.0-beta.1" >&2
  exit 2
fi
test "$(uname -s)" = Darwin || { echo "macOS required" >&2; exit 1; }
out="$PWD/dist"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone --quiet --no-hardlinks . "$work/repo"
cd "$work/repo"
echo "Packaging $(git rev-parse HEAD) as $version"
npm --prefix frontend ci --registry=https://registry.npmjs.org --replace-registry-host=always --no-audit --no-fund
(cd frontend && node --experimental-strip-types --test *.test.mjs)
npm --prefix frontend run build
go test ./...
SEIKO_VERSION="$version" sh scripts/desktop.sh
app=bin/SeikoGW.app
plutil -lint "$app/Contents/Info.plist"
arch=$(lipo -archs "$app/Contents/MacOS/SeikoGW")
case "$arch" in arm64|x86_64) ;; *) echo "Unexpected architecture: $arch" >&2; exit 1 ;; esac
file="SeikoGW-$version-macOS-$arch.zip"
ditto -c -k --norsrc --keepParent "$app" "$work/$file"
ditto -x -k "$work/$file" "$work/check"
codesign --verify --deep --strict "$work/check/SeikoGW.app"
dmg="${file%.zip}.dmg"
sh scripts/dmg.sh "$app" "$work/$dmg"
cd "$work"
shasum -a 256 "$file" "$dmg" > SHA256SUMS.txt
mkdir -p "$out"
cp "$file" "$dmg" SHA256SUMS.txt "$out/"
echo "$out/$file"
echo "$out/$dmg"
