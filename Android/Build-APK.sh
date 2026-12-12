#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
command -v gradle >/dev/null || { echo 'Install Gradle 8.9 and Android SDK 35 / JDK 17 first.' >&2; exit 1; }
gradle --no-daemon :app:assembleDebug
mkdir -p ../dist
cp app/build/outputs/apk/debug/app-debug.apk ../dist/BatteryLab-Companion-2.7.8-debug.apk
(cd ../dist; sha256sum BatteryLab-Companion-2.7.8-debug.apk > SHA256SUMS-Android.txt)
