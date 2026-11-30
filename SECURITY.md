# Security and privacy

This project is in beta. Do not run untrusted copies or turn off Windows security to run unsigned software. The build uses native Win32/COM interfaces with no network calls, external Go modules, administrator privileges, code injection or credential access.

Potential limitations: Windows may preserve session mute after a forced termination; manually unmute Spotify in Volume Mixer. A manually muted session is not automatically restored by AdShh. Unknown or expired session identifiers are skipped. Some heuristics may be wrong. Windows audio access failures and save errors are visible in the UI/diagnostics, not sent remotely.

Before a public repository is opened, configure private vulnerability reporting (or a dedicated maintainer contact), enable branch protection and review access. Do not include credentials, personal paths, track titles or unrelated Windows data in reports. Only share the diagnostic information you choose to disclose.
