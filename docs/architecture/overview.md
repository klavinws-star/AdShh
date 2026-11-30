# Architecture

## Module boundaries

| Path | Responsibility |
| --- | --- |
| cmd/adshh | Windows entry point, native UI, application state and platform adapters |
| internal/audio | Testable mute ownership, session scan ordering and enumerator cache lifecycle |
| internal/artwork | Bounded artwork input, image normalization and thumbnail resizing |
| internal/recovery | Session ownership journal and explicit recovery retry |
| internal/storage | Background save batching and file replacement |
| cmd/adshh/assets | Embedded icon, sound and mascot assets |
| cmd/adshh/nativecover | Optional native WinRT artwork helper |
| browser-extension | Chromium MV3 tab-level protection and optional status reporting |
| installer | Per-user installation, local rollback, signed-manifest verification |
| scripts | Developer verification scripts |
| docs/ci | Windows test and build workflow template (not yet activated) |

The desktop application still uses a single integration package for shared Windows state. Further extraction of media, statistics and UI should proceed incrementally, with regression tests rather than empty placeholder packages.

## Runtime flow

Media metadata / window signal -> classification -> mute decision -> Windows audio-session worker -> readback -> owned-session recovery and statistics.

The UI reads application snapshots. Audio COM calls and their owned references are kept on the dedicated locked OS thread. Browser reports arrive through Native Messaging; they contain only aggregate counts and do not control desktop audio.

## Design decisions

- Keep mute ownership separate from external/user mutes.
- Prefer fast cached session handling and verify mixer state.
- Keep resource embeddings with the consuming application for reliable Go builds.
- Treat update signature verification, platform compatibility and runtime acceptance as separate concerns.