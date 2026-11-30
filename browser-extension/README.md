# AdShh Browser Preview 0.4

Requires Chrome/Edge (Chromium 120+) and desktop AdShh Beta 45 for optional integration.
Open chrome://extensions or edge://extensions, enable Developer mode and Load unpacked the extracted browser-extension folder. Reload Spotify Web Player. The ad mute toggle and desktop integration toggle are separate and opt-in.

Native Messaging is registered per user by the desktop installer. No localhost server, remote requests, credentials, track titles or history. The report contains protocol version, enabled flag, Spotify tab count and extension-owned muted tab count only. It is shown in desktop Diagnostics; the last report expires after 90 seconds. Multiple browser instances report independently; desktop shows the most recent report, not a combined total. Turning off integration stops new reports.

The extension remains independent of desktop mute control. Native host registration is removed on uninstall or rollback below Beta 45. No browser extension is automatically installed.

Automated tests: node --test rules.test.js background.test.js.
The actual installed native executable has been tested over framed stdin/stdout with a simulated browser sender. Live Chrome/Edge extension messaging and real Spotify ad playback remain acceptance gates.