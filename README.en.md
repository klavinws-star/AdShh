[![AdShh - More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

[**Download Windows x64**](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.1/AdShh-2.0.0-rc.1-windows-x64.zip) · [Interactive demo](https://klavinws-star.github.io/AdShh/) · [Русский](README.md)

**2.0.0-rc.1 · Windows desktop · Experimental pre-release**

AdShh is an experimental local audio utility with a native tray interface, media controls, album artwork, a customizable mascot and audio-session diagnostics. The current build also includes automatic ad muting for Spotify and an optional browser extension. It does not skip ads, request Spotify credentials or send listening history to a server.

[Русская версия](README.md) · [Acceptance results](RC1-ACCEPTANCE.md) · [Security](SECURITY.md) · [Release checklist](RELEASE_CHECKLIST.md)

## Product film

[![Watch the AdShh product film](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/#product-film)

45-second recording of the actual application with Russian captions, showing muting, audio restoration, settings, media controls and statistics. [Watch with sound](https://klavinws-star.github.io/AdShh/#product-film).

## Explore the project

[Architecture](docs/architecture/overview.md) · [Development milestones](docs/development/milestones.md) · [Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md)

<img src="docs/media/desktop-idle.png" width="280" alt="Actual RC 1 Windows interface">

Extract the entire ZIP and run Setup.cmd. The animated banner is a product simulation; the screenshot shows the actual RC 1 application.

## Status

An earlier RC 1 build was installed and tested on Windows 11 x64; the published refactored package passed local tests and package validation, but has not been reinstalled separately. The local test suite passed 208 Go test/subtest entries, 12 browser tests and 10 signed-update verification tests. Actual uninstall/reinstall preserved settings; Chrome Native Messaging was verified in an isolated profile. Audible ad latency, live track saving, reboot and crash recovery during ads remain unverified.

**Platform terms:** Spotify's User Guidelines prohibit creating or distributing tools designed to block advertisements. Local muting does not automatically resolve this issue. This pre-release is not a determination of compliance. This project is independent and is not endorsed by Spotify.

## Build locally

Use a supported Go toolchain on Windows. No additional Go modules are required.

```powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary (Join-Path $PWD 'AdShh.exe')
```

The cmd/adshh package implements the native Windows interface and audio worker. Embedded artwork is in cmd/adshh/assets; native browser integration is in browser-extension; the PowerShell installation and signed-package verification scripts are in installer. The optional native cover helper is in cmd/adshh/nativecover.

## Release and privacy

The local installer preserves settings, offers rollback and registers per-user startup and uninstall entries. Update validation supports signed manifests and version ordering, but no production key, online feed or automatic check schedule is provisioned. Executables are unsigned. Do not disable Windows security.

Diagnostics are local. Browser status reports include only enabled state and tab/mute counts. Review any diagnostics before sharing.

## License

No public license has been selected. Public visibility is not a grant of an open-source license.
