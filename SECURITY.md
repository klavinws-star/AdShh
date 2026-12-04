# Security and privacy

The desktop app is available on the stable 2.0 channel; the browser extension remains a preview. Do not run untrusted copies or turn off Windows security to run unsigned software. The desktop audio and media functions use native Win32/COM interfaces without external Go modules, code injection or Spotify credential access. The optional updater can explicitly fetch an HTTPS update package; no production feed or automatic update schedule is configured. The per-user installer does not require administrator privileges.

Potential limitations: Windows may preserve session mute after a forced termination; manually unmute Spotify in Volume Mixer. A manually muted session is not automatically restored by AdShh. Unknown or expired session identifiers are skipped. Some heuristics may be wrong. Windows audio access failures and save errors are visible in the UI/diagnostics, not sent remotely.

For vulnerability reports, contact the maintainer privately; do not publish exploit details or private diagnostics in a public issue. Private vulnerability reporting and branch protection are not yet configured. Do not include credentials, personal paths, track titles or unrelated Windows data in reports. Only share the diagnostic information you choose to disclose.
