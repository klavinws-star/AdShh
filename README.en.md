<div align="center">

[![AdShh — More music. Less noise.](docs/media/adshh-animated.svg)](https://klavinws-star.github.io/AdShh/)

## Let the music play. Let the noise fade.

AdShh is a native Windows audio companion that mutes Spotify ad breaks<br>
and restores audio when music resumes.

**[Download AdShh](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.2/AdShh-Setup.exe)** &nbsp; · &nbsp; **[Interactive demo](https://klavinws-star.github.io/AdShh/)**

<sub>2.0 RC 2 &nbsp; / &nbsp; Windows 11 x64 &nbsp; / &nbsp; Full + Lite &nbsp; / &nbsp; EXE</sub>

[Chrome / Edge extension](#03--adshh-browser) &nbsp; · &nbsp; [Русский](README.md) &nbsp; · &nbsp; [Architecture](docs/architecture/overview.md) &nbsp; · &nbsp; [Development milestones](docs/development/milestones.md)

</div>

<br>

## 01 / In action

[![Watch the AdShh product film](docs/media/product-film-poster.jpg)](https://klavinws-star.github.io/AdShh/#product-film)

<div align="center">

**[▶ Watch with sound](https://klavinws-star.github.io/AdShh/#product-film)**

<sub>45 seconds · actual application footage · Russian captions</sub>

</div>

<br>

## 02 / One compact window

<table>
<tr>
<td width="37%" align="center"><img src="docs/media/desktop-idle.png" width="290" alt="Actual AdShh RC 1 interface"></td>
<td width="63%">
<h3>Quiet by design</h3>
<p><strong>Automatic muting</strong><br>Local audio-session control without skipping advertisements.</p>
<p><strong>Media controls</strong><br>Playback, track information and album artwork.</p>
<p><strong>Personalization</strong><br>Animated mascot, startup options and local statistics.</p>
<p><strong>Browser integration</strong><br>Standalone Chrome and Edge extension with three window layouts.</p>
</td></tr></table>

<sub>The screenshot shows the actual RC 1 app; the animated banner is an illustrative demo.</sub>

<br>

## 03 / AdShh Browser

**The same AdShh — directly in Chrome and Edge.** The extension can run independently of the Windows app. Local Spotify Web ad-break muting, animated mascot and supported media controls.

[![Three AdShh Browser layouts](docs/media/browser-showcase.svg)](browser-extension/README.md)

[**Download extension ZIP**](https://github.com/klavinws-star/AdShh/releases/download/browser-v0.5.0-preview/AdShh-Browser-0.5.0-preview.zip) · [Installation](browser-extension/README.md) · [Release](https://github.com/klavinws-star/AdShh/releases/tag/browser-v0.5.0-preview)

Extract the ZIP, open `chrome://extensions` or `edge://extensions`, enable Developer mode and load the unpacked folder.

<sub>Preview · demonstration track data in screenshots · not a Chrome Web Store release.</sub>

<br>

## 04 / Installation

![New AdShh installer](docs/media/setup-rc2.png)

1. [Download AdShh-Setup.exe](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.2/AdShh-Setup.exe).
2. Select Full (player and artwork) or Lite (compact tray menu).
3. Choose startup, desktop shortcut and launch options.

Both editions share the same audio engine. Per-user installation, no administrator privileges required.

[QA evidence and RC 2 limitations](docs/rc2-acceptance.md) · [SHA-256](https://github.com/klavinws-star/AdShh/releases/download/v2.0.0-rc.2/SHA256SUMS.txt) · [Security](SECURITY.md)

Unsigned package. Do not disable Windows security.

## 05 / Architecture

**Go · Win32 · Core Audio · COM · WinRT · PowerShell · JavaScript**

The desktop app uses a dedicated audio worker and independent packages for audio-session ownership, artwork, recovery and persistence. Chromium integration uses optional Native Messaging. The installer supports rollback and signed-manifest validation.



| Module | Responsibility |
| :--- | :--- |
| [cmd/adshh](cmd/adshh) | Native Windows UI, integration and platform adapters |
| [internal/audio](internal/audio) | Session ownership and mute scheduling |
| [internal/artwork](internal/artwork) | Bounded artwork decoding and resizing |
| [internal/recovery](internal/recovery) | Ownership journal and explicit recovery |
| [internal/storage](internal/storage) | Background persistence and atomic writes |
| [browser-extension](browser-extension) | Chromium extension and optional reporting |
| [installer](installer) | Installation, rollback and update validation |

[Architecture details](docs/architecture/overview.md)

<br>

## 06 / Reliability and testing

<table>
<tr>
<td align="center" width="33%"><h2>208</h2><strong>Go</strong><br><sub>tests and subtests</sub></td>
<td align="center" width="33%"><h2>12</h2><strong>Chromium</strong><br><sub>browser tests</sub></td>
<td align="center" width="33%"><h2>10</h2><strong>Update Trust</strong><br><sub>verification checks</sub></td>
</tr>
</table>

All listed checks passed locally. An earlier RC 1 build was installed, uninstalled and reinstalled on Windows 11 x64, with settings preserved and isolated Chrome Native Messaging verified. The published refactored package passed local tests and package validation; it has not yet been reinstalled separately. Audible ad latency, live track saving, reboot and crash recovery during ads require further validation.

[Acceptance report](RC1-ACCEPTANCE.md) · [CI template](docs/ci/build.yml) (not activated)

<br>

## 07 / From prototype to RC 1

| Stage | Result |
| :--- | :--- |
| Prototype | Windows audio-session control |
| Audio engine | Detection and verified mute ownership |
| Atelier | Native UI, artwork and animated mascot |
| Reliability | Startup, recovery journal and caching |
| RC 1 | Installer, rollback, Chromium integration and regression tests |
| Publication | Modular source layout, interactive showcase and product film |

[Development milestones](docs/development/milestones.md) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md)

<br>

## 08 / Build from source

Use Go 1.23 or newer on Windows and Node.js for browser tests.

```powershell
go test -count=1 ./...
go build -trimpath -ldflags '-s -w -H windowsgui' -o AdShh.exe ./cmd/adshh
node --test browser-extension/rules.test.js browser-extension/background.test.js
powershell -NoProfile -File scripts/test-update.ps1 -Binary ./AdShh.exe
```

## 09 / Project status

AdShh is independent of Spotify. Automatic muting may conflict with Spotify's User Guidelines. The experimental pre-release is unsigned and does not establish compliance. No open-source license has been granted. No production update feed or automatic update schedule is configured.

[Distribution considerations](docs/distribution.md) · [Security and privacy](SECURITY.md) · [Roadmap](ROADMAP.md)
