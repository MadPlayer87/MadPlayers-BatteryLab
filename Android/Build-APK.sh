#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
command -v gradle >/dev/null || { echo 'Install Gradle 8.9 and Android SDK 35 / JDK 17 first.' >&2; exit 1; }
version="$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' ../Quellcode/support.go)"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
grep -Eq "^[[:space:]]*versionName[[:space:]]+['\"]${version//./\\.}['\"][[:space:]]*$" app/build.gradle
mode="${1:-debug}"
mkdir -p ../dist
case "$mode" in
  debug) gradle --no-daemon :app:assembleDebug; out=app/build/outputs/apk/debug/app-debug.apk ;;
  release)
    [[ -n "${BL_ANDROID_KEYSTORE:-}" && -f "$BL_ANDROID_KEYSTORE" && -n "${BL_ANDROID_KEY_PASSWORD:-}" ]] || { echo 'Release signing key missing; refusing unsigned release.' >&2; exit 1; }
    gradle --no-daemon :app:assembleRelease; out=app/build/outputs/apk/release/app-release.apk ;;
  *) echo 'Usage: Build-APK.sh [debug|release]' >&2; exit 2 ;;
esac
name="BatteryLab-Companion-${version}-${mode}.apk"
cp "$out" "../dist/$name"
(cd ../dist; sha256sum "$name" > SHA256SUMS-Android.txt)
