# AdShh 2.0.0-rc.1 - Release candidate

## Verified on Windows 11 x64
- 208 Go test/subtest PASS entries.
- 12 Node browser tests and 10 signed update verification tests passed.
- Installed executable version and SHA-256 verified.
- Actual uninstall and fresh reinstall on this PC: settings hash unchanged during uninstall, startup and rollback restored, registry and native host cleanup verified.
- Installer rejects incomplete package and wrong checksum.
- Chrome extension loaded in a separate temporary Chrome profile and successfully sent a real Native Messaging request; temporary profile removed. No real Spotify ad playback was exercised.
- Native host executable framed protocol test passed.
- RC version ordering supports beta < rc < stable.
- Go vet initially reported existing unsafe.Pointer usage in Windows COM code. Review these interop warnings before public release.

## Public release blockers
- Real music/ad transitions, audible latency, manual mute, multi-device, sleep/reboot and forced termination during ad.
- Live Spotify liked-track save and controls.
- Clean Windows 10/11 machines, DPI and accessibility, Chrome/Edge real playback. Cross-builds alone do not prove compatibility.
- Production signing, HTTPS update feed, automatic update schedule and online test.
- Confirm distribution rights, platform terms, license and publisher identity; publish only after review.

This is an unsigned local release candidate, not a public stable release.
# Historical checklist
# Beta 32 acceptance gate

- [x] Go tests (164 test/subtest PASS lines), race check, go vet.
- [x] Windows x64 cross-build and cross-compiled test binary.
- [x] Browser rule tests (3), JS syntax.
- [ ] Actual Windows Spotify ad detection and audible latency, restore after forced termination, user mute, multi-endpoint, sleep/resume.
- [ ] Actual Windows installer and rollback, startup after login, DPI and performance measurements.
- [ ] Actual Chrome/Edge extension playback and mute ownership, tab navigation, background throttling and disable; review platform terms.
- [ ] Trusted code signing and authenticated online update distribution.

# Release gates — 2.0 Atelier Beta 29

## Completed in the development environment

- [x] Native Go logic tests, including detector false positives, explicit-ad priority, candidate timing, idle schedule and process changes.
- [x] Linux race-enabled tests of platform-independent code.
- [x] Windows x64, ARM64 and x86 cross-build and test-executable compilation.
- [x] Embedded version, icon and manifest resources for all architectures.
- [x] Documentation and CI workflow source; local hashes packaged separately.
- [x] Beta regression tests: restoration and mute error status, invalid media values, live counter, transient metadata errors, volume label.

- [x] Background save worker tests, including shutdown flush and non-blocking enqueue.

- [x] Unit tests for flyout placement, including negative monitor coordinates and small work areas.

## Required before public distribution

- [ ] Test flyout anchoring, overflow tray, auto-hide taskbar, focus dismissal, menu and dialogs on Windows; check monitor changes and taskbar sides.

- [ ] Confirm applicable Spotify terms and distribution rights; choose an actual license and copyright owner; review branding.
- [ ] Build from a currently supported Go release using CI; examine build logs and provenance. Local build used Go 1.23.2.
- [ ] Test Windows 10 x64, Windows 11 x64; test actual ARM64 and x86 devices before advertising support. Test current standalone and Store Spotify clients in multiple locales.
- [ ] Test music → ad → music at least 20 times per tested configuration; measure audible ad onset and mute latency independently. Include podcasts, manual skipping, pauses, minimize/tray, Bluetooth, USB, headphones, output switches, multiple sessions, manual mute, Spotify restart, Windows sleep, shutdown and app update.
- [ ] Verify title detection on English/Russian and additional localized ad titles; verify no false muting from ordinary tracks or Spotify navigation. Compare compatibility mode on/off.
- [ ] Force app termination while muted; verify recovery guidance; check normal exit restores only AdShh-owned mutes. Test two instances and startup path changes.
- [ ] Verify desktop at 100%, 125%, 150%, 200% DPI, smaller screens, multiple monitors; check every English/Russian label, mouse and keyboard accessibility. Custom-drawn UI still needs accessibility review.
- [ ] Measure CPU, memory and timing on physical Windows. Do not publish unmeasured performance claims.
- [ ] Test tray loss/re-registration after Explorer restart, resume from suspend, and keyboard shortcuts on real Windows.
- [ ] Verify settings persistence, corrupted settings recovery, read-only app folder and non-admin user.
- [ ] Sign final EXEs with verified publisher identity, scan files and verify signatures. Repackage and regenerate SHA-256 hashes after signing.
- [ ] Publish a clearly labeled beta release only when distribution is permitted. No automated update mechanism is implemented; do not advertise one. Configure GitHub issues/private security reporting and optional donation link yourself.

## Example release copy (draft, only after rights review)

AdShh 2.0 Atelier Beta 10 — lightweight Windows desktop audio utility. English and Russian interface, optional startup, local settings, improved detection and diagnostics. Choose your system architecture; extract and launch. Test release: report issues with your Windows/Spotify version and the diagnostic dialog, without personal data. No claim of zero ad latency or universal compatibility.

### Beta 12 artwork acceptance (Windows, pending)
- Play several songs with distinct album artwork; show/hide the dashboard, switch tracks during loading and verify no stale artwork.
- Verify F1 `Artwork backend`, `Artwork`, `Artwork attempts`; if no thumbnail is exposed, confirm placeholder.
- Verify playback metadata stays responsive during cover retrieval and ad detection still functions.
- Build the optional native x64 edition using `scripts/build-native-x64.bat` on a Windows SDK host; repeat acceptance tests.

## Beta 15 specific

- [x] Native Go stream bounds, short reads, corrupt BMP and image scaling tests.
- [x] Cross-compiled Windows x64 application and test binary.
- [ ] Run on Windows with Spotify; confirm native `Artwork direct` and `Artwork render` statuses, switch tracks, test advertisements and shutdown.
- [ ] Check Windows native media overlay if the thumbnail is absent.

## Beta 29
- [x] Flyout dismissal state tests (outside press, denied foreground, protected drag/modal).
- [x] Pending player command visibility test; Linux race-enabled tests and Windows x64 cross-build.
- [ ] Verify actual outside clicks, Alt+Tab, menu and modal focus, slider capture and player commands after dismissal on Windows.
- [ ] Measure resource use and real ad mute latency; see docs/review-beta29.md.

### Beta 30 manual acceptance (pending)
- Compare ad block count and elapsed confirmed mute time before/after sleep and device changes.
- Disable protection during an ad, then verify Spotify volume is restored; repeat with a user-muted session and verify it remains untouched.
- Kill process during a mute: recovery is not implemented; manually restore via Windows mixer. Do not mark this test passed.
- Verify previous settings migrate and stored totals remain unchanged before new ads.
