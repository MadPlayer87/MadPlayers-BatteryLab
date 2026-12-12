# Linux AppImage – BatteryLab 2.7.12

Both compiled Linux variants are available as prepared AppDirs (x86_64 and aarch64). The local environment does not contain appimagetool and cannot fetch external build tools, so **no finished `.AppImage` is included**. The AppDir is a normal extracted application directory, not an AppImage. The workflow and build script produce genuine Type-2 AppImages when the official tool is available.

## Immediately usable Linux version

Extract the AppDir archive into a writable directory and run the matching architecture:

```bash
./BatteryLab-x86_64.AppDir/AppRun
# or, on a 64-bit ARM device:
./BatteryLab-aarch64.AppDir/AppRun
```

If permissions were lost on extraction: `chmod +x BatteryLab-*.AppDir/AppRun BatteryLab-*.AppDir/usr/bin/BatteryLab`. The Go process starts a local UI in your browser. The browser tab is not the process; use STOP and Exit to shut down safely. `--no-browser` prints the private local URL. Do not share that URL. Logs stay beside the AppDir, not inside it.

## Build actual AppImages

Obtain the official `appimagetool` for the build machine from https://github.com/AppImage/appimagetool/releases (version 1.9.1 used in CI; verify the upstream checksum/identity where available). Make it executable, then from the repository root:

```bash
APPIMAGETOOL=/absolute/path/to/appimagetool-x86_64.AppImage bash Build-AppImage.sh
```

For prepared AppDirs without installing Go, use `Pack-AppImages.sh` supplied in the AppDir bundle. Both scripts pass `ARCH=x86_64` or `ARCH=aarch64` and `APPIMAGE_EXTRACT_AND_RUN=1` to the official tool. Internet may be needed for the Type-2 runtime. CI uses a versioned tool download. The CI result can be downloaded from Actions → Android companion and Linux AppImages → BatteryLab-AppImages. CI has not yet been executed for this change.

Expected artifacts:
- `MadPlayers_BatteryLab_2.7.16_linux_x86_64.AppImage`
- `MadPlayers_BatteryLab_2.7.16_linux_aarch64.AppImage`

Place the AppImage in a writable user folder and make it executable. The actual AppImage runtime supplies `APPIMAGE`; BatteryLab uses that file's parent for the dated measurement archive. If FUSE is unavailable, try the runtime's `--appimage-extract-and-run` support. A local browser and desktop session are still required for the UI, USB access still needs the proper user group, and ESP-IDF 5.5.x is still a separate prerequisite for flashing a blank ESP32. No sudo for BatteryLab itself. Existing ESP32 firmware stays compatible.

Official documentation: https://docs.appimage.org/introduction/software-overview.html
