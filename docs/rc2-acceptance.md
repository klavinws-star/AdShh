# AdShh 2.0.0-rc.2 — acceptance record

## Verified evidence

| Check | Result | Scope |
| --- | --- | --- |
| Clean Windows 11 Sandbox install, SHA-256, running process | Pass | RC1, automated guest report |
| Startup and uninstall registration, uninstall, reinstall | Pass | RC1, automated guest report |
| Spotify installation and valid vendor signature | Pass | RC1, Spotify desktop 1.3.12.2781 |
| Spotify login and playback | Confirmed | RC1, user session |
| Live ad muting | Maintainer reported success | RC1; not independently instrumented |
| Go regression suite, including Lite menu | Pass on final RC2 build | RC2 changes, Windows x64 |
| EXE setup smoke and visual preview | Pass on final RC2 build | RC2 changes, Windows x64 |
| Browser JavaScript tests | 28 passed, 0 failed | RC2 source tree |
| Signed-manifest validation tests | 10 passed | RC2 executable; test key only |

## Scope and limitations

Full and Lite share the same audio detection, mute ownership, media signals and recovery engine. Lite omits the full player UI and artwork worker. This architectural choice does not establish measured equivalence of real ad performance. Full GUI lifecycle, live Lite playback, audible latency, Windows 10, multiple endpoints, sleep/reboot, forced termination, accessibility and production code signing remain to be verified. No production signed update feed is configured. Browser preview testing is separate. This is a release candidate, not an unconditional stable certification.

See [historical RC1 record](development/rc1-acceptance.md) and [security guidance](../SECURITY.md).
