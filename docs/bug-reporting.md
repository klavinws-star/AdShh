# Reporting an AdShh problem

Use this checklist to distinguish Windows audio-session problems from browser-extension problems. It does not imply that every configuration is supported.

## Include in a report

- Exact AdShh version and installation type (Windows RC or standalone Chromium extension).
- Windows version and architecture; for the extension, browser name and version.
- Reproduction steps, expected behavior and observed behavior.
- Whether Spotify was playing music or an advertisement, whether its window was minimized, and whether sound was restored afterwards.
- Whether the problem persists after a normal restart. Avoid repeatedly triggering loud audio to reproduce a fault.

## Windows application

If audio remains muted, stop the test and restore the affected application's volume in Windows Volume Mixer. Check whether only Spotify or other applications are affected. Include the approximate time of the incident and whether AdShh exited normally. Do not disable Windows security tools or bypass signature warnings.

## Browser extension

Record which browser is in use, the selected interface mode, and whether the issue occurs with the Spotify Web tab in the foreground or background. If both Windows and browser versions are running, note that fact and test each independently where practical.

## Privacy and security

Redact account identifiers, access tokens, personal paths and unrelated browser data. Do not publish full browser storage, cookies, or private logs. Follow [SECURITY.md](../SECURITY.md) for security-related reports.

See the [RC acceptance report](development/rc1-acceptance.md) and [browser installation guide](../browser-extension/README.md) for known verification boundaries.
