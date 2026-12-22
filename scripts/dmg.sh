#!/bin/sh
# Arguments are a signed app bundle and a new image path.
set -eu
app=${1:?Missing app bundle}
image=${2:?Missing output image}
work=$(mktemp -d)
mounted=false
cleanup() {
  if [ "$mounted" = true ]; then
    hdiutil detach "$work/mount" || return 1
  fi
  rm -rf "$work"
}
trap cleanup EXIT
mkdir "$work/stage" "$work/mount"
ditto --norsrc "$app" "$work/stage/SeikoGW.app"
ln -s /Applications "$work/stage/Applications"
hdiutil create -quiet -volname SeikoGW -fs HFS+ -format UDZO -srcfolder "$work/stage" "$image"
hdiutil verify -quiet "$image"
hdiutil attach -quiet -readonly -nobrowse -mountpoint "$work/mount" "$image"
mounted=true
test "$(readlink "$work/mount/Applications")" = /Applications
codesign --verify --deep --strict "$work/mount/SeikoGW.app"
cmp "$app/Contents/MacOS/SeikoGW" "$work/mount/SeikoGW.app/Contents/MacOS/SeikoGW"
