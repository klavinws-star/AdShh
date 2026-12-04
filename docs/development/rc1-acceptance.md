# AdShh 2.0.0-rc.1 - Release candidate

## Verified on Windows 11 x64
- 208 Go test/subtest PASS entries.
- 12 Node browser tests and 10 signed update verification tests passed.
- Installed executable version and SHA-256 verified.
- Actual uninstall and fresh reinstall on this PC: settings hash unchanged during uninstall, startup and rollback restored, registry and native host cleanup verified.
- Installer rejects incomplete package and wrong checksum.
- Chrome extension loaded in a separate temporary Chrome profile and successfully sent a real Native Messaging request; temporary profile removed. No real Spotify ad playback was exercised.
- Native host executable framed protocol test passed.
- RC version ordering supports beta < rc < stable.
- Go vet initially reported existing unsafe.Pointer usage in Windows COM code. Review these interop warnings before public release.

## Public release blockers
- Real music/ad transitions, audible latency, manual mute, multi-device, sleep/reboot and forced termination during ad.
- Live Spotify liked-track save and controls.
- Clean Windows 10/11 machines, DPI and accessibility, Chrome/Edge real playback. Cross-builds alone do not prove compatibility.
- Production signing, HTTPS update feed, automatic update schedule and online test.
- Confirm distribution rights, platform terms, license and publisher identity; publish only after review.

This is an unsigned local release candidate, not a public stable release.