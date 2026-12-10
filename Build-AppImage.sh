#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "$0")" && pwd)"
version="$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' "$here/Quellcode/support.go")"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
mode="${1:-}"
if [[ "$mode" != "" && "$mode" != "--appdir-only" ]]; then echo "Usage: $0 [--appdir-only]" >&2; exit 2; fi
mkdir -p "$here/dist"
for goarch in amd64 arm64; do
  case "$goarch" in amd64) arch=x86_64;; arm64) arch=aarch64;; esac
  appdir="$here/dist/BatteryLab-$arch.AppDir"
  mkdir -p "$appdir/usr/bin" "$appdir/usr/share/licenses/BatteryLab"
  (cd "$here/Quellcode"; CGO_ENABLED=0 GOOS=linux GOARCH="$goarch" go build -trimpath -ldflags='-s -w' -o "$appdir/usr/bin/BatteryLab" .)
  chmod +x "$appdir/usr/bin/BatteryLab"
  cp "$here/Quellcode/branding/icon.png" "$appdir/batterylab.png"
  cp "$appdir/batterylab.png" "$appdir/.DirIcon"
  cp "$here/LICENSE" "$here/THIRD-PARTY-NOTICES.md" "$here/licenses/Go-LICENSE.txt" "$here/licenses/Go-PATENTS.txt" "$appdir/usr/share/licenses/BatteryLab/"
  cat > "$appdir/BatteryLab.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=MadPlayer's BatteryLab
Comment=Battery testing software for YPSDZ
Exec=BatteryLab
Icon=batterylab
Terminal=true
Categories=Utility;Science;
DESKTOP
  cat > "$appdir/AppRun" <<'APPRUN'
#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "$0")" && pwd)"
# Direct execution of an unpacked AppDir, including --appimage-extract-and-run.
if [[ -z "${APPIMAGE:-}" ]]; then export BATTERYLAB_PORTABLE_DIR="$(dirname -- "$here")"; fi
exec "$here/usr/bin/BatteryLab" "$@"
APPRUN
  chmod +x "$appdir/AppRun"
  if [[ "$mode" == "--appdir-only" ]]; then continue; fi
  tool="${APPIMAGETOOL:-$(command -v appimagetool || true)}"
  if [[ -z "$tool" || ! -x "$tool" ]]; then echo 'Install official appimagetool or set APPIMAGETOOL to its executable path. AppDirs are ready.' >&2; exit 3; fi
  export ARCH="$arch" APPIMAGE_EXTRACT_AND_RUN=1
  "$tool" --no-appstream "$appdir" "$here/dist/MadPlayers_BatteryLab_${version}_linux_${arch}.AppImage"
  chmod +x "$here/dist/MadPlayers_BatteryLab_${version}_linux_${arch}.AppImage"
done
if [[ "$mode" != "--appdir-only" ]]; then (cd "$here/dist"; sha256sum ./*.AppImage > SHA256SUMS-AppImage.txt); fi
