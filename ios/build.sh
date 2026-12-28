#!/bin/sh
# ios/build.sh core      the journal's code, for the phone and the simulator (ios/core)
# ios/build.sh sim       the app for the simulator
# ios/build.sh archive   the app for a phone, signed, in ios/build/9mm.xcarchive
# ios/build.sh upload    archive, then send it to TestFlight
#
# Needs a Mac with Xcode 16 or later and Go. Signing needs ios/Local.xcconfig; see ios/Config.xcconfig.
set -eu
cd "$(dirname "$0")"
MIN=17.0

core() {
  for sdk in iphoneos iphonesimulator; do
    target=arm64-apple-ios$MIN
    [ $sdk = iphonesimulator ] && target=$target-simulator
    flags="-target $target -isysroot $(xcrun --sdk $sdk --show-sdk-path)"
    mkdir -p core/$sdk
    (cd .. && CGO_ENABLED=1 GOOS=ios GOARCH=arm64 CC="$(xcrun --sdk $sdk --find clang)" \
      CGO_CFLAGS="$flags -Os" CGO_LDFLAGS="$flags" \
      go build -trimpath -ldflags "-s -w" -buildmode=c-archive -o ios/core/$sdk/libnine.a ./ios/bridge)
    rm -f core/$sdk/libnine.h
  done
}

sim() {
  core
  xcodebuild -project 9mm.xcodeproj -scheme 9mm -destination 'generic/platform=iOS Simulator' \
    -derivedDataPath build/sim ARCHS=arm64 CODE_SIGNING_ALLOWED=NO -quiet build
}

archive() {
  test -f Local.xcconfig || { echo "Make ios/Local.xcconfig first; ios/Config.xcconfig says how."; exit 1; }
  core
  xcodebuild -project 9mm.xcodeproj -scheme 9mm -destination 'generic/platform=iOS' -archivePath build/9mm.xcarchive \
    -allowProvisioningUpdates CURRENT_PROJECT_VERSION="$(date -u +%Y%m%d%H%M)" -quiet archive
  echo "archived: ios/build/9mm.xcarchive"
}

upload() {
  archive
  cat > build/export.plist <<X
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>method</key><string>app-store-connect</string>
<key>destination</key><string>upload</string>
<key>signingStyle</key><string>automatic</string>
</dict></plist>
X
  xcodebuild -exportArchive -archivePath build/9mm.xcarchive -exportPath build/export \
    -exportOptionsPlist build/export.plist -allowProvisioningUpdates
}

case "${1:-}" in
core | sim | archive | upload) "$1" ;;
*) sed -n '2,7s/^# \{0,1\}//p' "$0"; exit 1 ;;
esac
