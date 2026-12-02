# AdShh Browser Preview 0.5.0

Chrome / Edge (Chromium 120+). Unpacked preview; not a Chrome Web Store release.

## Installation
Extract the entire ZIP to a permanent folder. Open chrome://extensions (or edge://extensions), enable Developer mode, select Load unpacked, then select the extracted folder. Reload any existing Spotify Web Player tabs. Enable ad muting explicitly.

## Features
- Local ad muting, limited to Spotify Web Player; ads are not skipped.
- Atelier-inspired interface, original mascot animation, compact mode and diagnostics.
- Current track metadata and playback controls when supported by the Spotify page. Like, seek and volume are disabled if their matching native controls cannot be identified.
- Commands are bound to the displayed track; stale commands are rejected.
- Optional desktop integration through Native Messaging, independent of muting.

Track details are read in the current Spotify tab and displayed in the popup. Artwork may load from allowlisted Spotify image CDN hosts. Track details and history are not sent to the desktop app. The local desktop report contains only protocol version, enabled state, Spotify tab count and extension-owned muted tab count.

## Three window layouts

Choose a layout below the mascot or in Settings. The selection is saved locally.

| Full | Compact | Mini |
| --- | --- | --- |
| <img src="../docs/media/browser/full.png" width="230" alt="Full browser layout"> | <img src="../docs/media/browser/compact.png" width="230" alt="Compact browser layout"> | <img src="../docs/media/browser/mini.png" width="185" alt="Mini browser layout"> |

Screenshots are rendered from the current interface with demonstration track data.

## Verification
Run node --test rules.test.js background.test.js player-content.test.js player-clock.test.js in the source folder.
24 automated tests passed before the final layout refinements; those refinements were not retested at the request of the owner. Real Spotify playback, seek, volume, likes, and actual advertisement timing remain manual acceptance checks. No extra permissions added in this release.