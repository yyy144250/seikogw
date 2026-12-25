#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
sh scripts/builtin-extensions.sh
version=${SEIKO_VERSION:-dev}
short=${version#v}
short=${short%%-*}
if [ "$version" = dev ]; then short=0.0.0; fi
bundle="bin/SeikoGW.app/Contents"
mkdir -p "$bundle/MacOS" "$bundle/Resources"
cp assets/SeikoGW.icns "$bundle/Resources/SeikoGW.icns"
cp assets/Tokenizer-Licenses.txt "$bundle/Resources/Tokenizer-Licenses.txt"
CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -trimpath -ldflags "-s -w -X main.version=$version" -tags desktop,production -o "$bundle/MacOS/SeikoGW" ./cmd/seikogw
cat >"$bundle/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>SeikoGW</string>
<key>CFBundleIconFile</key><string>SeikoGW.icns</string>
<key>CFBundleIdentifier</key><string>com.seikogw.desktop</string>
<key>CFBundleName</key><string>SeikoGW</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$short</string>
<key>CFBundleVersion</key><string>$short</string>
<key>CFBundleGetInfoString</key><string>SeikoGW $version</string>
<key>NSBonjourServices</key><array><string>_seikogw._tcp</string></array>
<key>NSLocalNetworkUsageDescription</key><string>用于发现和连接你选择的局域网 SeikoGW 共享设备。</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
codesign --force --sign - bin/SeikoGW.app
touch bin/SeikoGW.app
