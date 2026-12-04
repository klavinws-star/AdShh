<div align="center">

**English** · [Русский](README.ru.md) · [Website](https://klavinws-star.github.io/AdShh/) · [Release notes](https://github.com/klavinws-star/AdShh/releases/tag/v2.1.0)


[![AdShh — More music. Less noise.](docs/media/adshh-animated.en.svg)](https://klavinws-star.github.io/AdShh/)

## Let the music play. Let the noise fade.

AdShh is a native Windows audio companion that mutes Spotify ad breaks<br>
and restores audio when music resumes.

<a href="https://github.com/klavinws-star/AdShh/releases/download/v2.1.0/AdShh-Setup.exe"><img src="docs/media/action-download.en.svg" width="230" alt="Download AdShh"></a> &nbsp; <a href="https://klavinws-star.github.io/AdShh/"><img src="docs/media/action-demo.en.svg" width="230" alt="Live demo"></a> &nbsp; <a href="docs/architecture/overview.md"><img src="docs/media/action-architecture.en.svg" width="230" alt="Architecture"></a>

<sub>2.1 Stable &nbsp; / &nbsp; Windows 11 x64 &nbsp; / &nbsp; Full + Lite &nbsp; / &nbsp; EXE</sub>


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

![AdShh 2.1 installer (English interface)](docs/media/setup-2.1-en.png)

1. [Download AdShh-Setup.exe](https://github.com/klavinws-star/AdShh/releases/download/v2.1.0/AdShh-Setup.exe).
2. Select Full (player and artwork) or Lite (compact tray menu).
3. Choose startup, desktop shortcut and launch options.

New in 2.1: bilingual setup and optional stable release notifications. Update installation remains manual. Both editions share the same audio engine. Per-user installation, no administrator privileges required.

[QA evidence and 2.1 limitations](docs/development/2.1-preview.md) · [SHA-256](https://github.com/klavinws-star/AdShh/releases/download/v2.1.0/SHA256SUMS.txt) · [Security](SECURITY.md)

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

| Desktop regression suite | Browser logic | Update manifest |
| :---: | :---: | :---: |
| 5 Go packages passed | 28 tests passed | 10 checks passed |

Full and Lite ad muting was manually confirmed by the maintainer; Lite was checked on the primary Windows system and Windows 11 Sandbox. Clean installation and removal were verified on RC1. The final 2.0 build passed the EXE setup smoke test and automated regression tests.

[Acceptance record and limits](docs/development/2.1-preview.md) · [Historical RC1](docs/development/rc1-acceptance.md) · [CI template](docs/ci/build.yml)

## 07 / From prototype to 2.0

| Stage | Result |
| :--- | :--- |
| Prototype | Windows audio-session control |
| Audio engine | Detection and verified mute ownership |
| Atelier | Native UI, artwork and animated mascot |
| Reliability | Startup, recovery journal and caching |
| RC 1 | Installer, rollback, Chromium integration and regression tests |
| 2.1 Stable | Bilingual setup, release notifications and 78 lifecycle assertions |
| 2.0 Stable | Full and Lite, single-file EXE and manual playback acceptance |

[Development milestones](docs/development/milestones.md) · [Changelog](CHANGELOG.md) · [Roadmap](docs/development/roadmap.md)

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

AdShh is independent of Spotify. Automatic muting may conflict with Spotify's User Guidelines. The stable desktop release is unsigned and does not establish compliance. Project-owned source code is available under the [MIT License](LICENSE). Third-party materials retain their own rights and terms. No production update feed or automatic update schedule is configured.

[Distribution considerations](docs/distribution.md) · [Security and privacy](SECURITY.md) · [Roadmap](docs/development/roadmap.md)


[Code signing policy](docs/code-signing.md) · [Windows build workflow](.github/workflows/windows-build.yml)
