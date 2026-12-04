## 2.1.0 — Bilingual setup and update notifications

- English/Russian setup with system locale detection and manual switching.
- Manual and opt-in automatic stable-release checks in Full and Lite; installation remains manual.
- 78 hosted lifecycle assertions, 10 signed-manifest tests, both installer locales and browser regression tests passed.
- Maintainer reported successful testing on both Windows systems.
- Unsigned package; SignPath approval pending.

## 2.0.0 — Full & Lite

- First stable-channel Windows x64 release after maintainer-reported real ad muting in Full and Lite, including Lite on the primary and sandbox Windows systems.
- Same shared engine and setup functionality as RC2; stable version metadata and refreshed release documentation.
- See docs/2.0-acceptance.md for verified scope and remaining limitations.

## 2.0.0-rc.2 — Full & Lite

- Single-file graphical EXE installer; edition selection, optional startup, desktop shortcut and launch in tray.
- Lite: shared audio detection, mute and recovery engine with a compact tray menu and no artwork worker.
- Redesigned setup with original high-resolution icon, olive palette, DPI-aware layout and edition cards.
- Windows 11 Sandbox RC1 install/uninstall/reinstall passed; maintainer reported successful real Spotify ad muting. RC2 verification scope and remaining limitations are documented in docs/rc2-acceptance.md.

## Post-RC 1 - Recovery module

- Extract ownership journal and retry logic into internal/recovery; local regression tests passed.

## Post-RC 1 - Module boundaries and presentation

- Extract bounded artwork decoding and background persistence into separate internal packages.
- Add repository banner and actual installed RC 1 idle panel screenshot.

## Post-RC 1 - Repository organization

- Move Windows application and embedded assets to cmd/adshh.
- Extract audio ownership, scan scheduling and enumerator cache to internal/audio.
- Update build scripts, CI workflow, documentation and roadmap. All 208 Go, 12 browser and 10 update checks passed locally.

## 2.0.0-rc.1

- RC version support in signed updater; preflight checks before stopping app; uninstall recovery refusal restarts app if needed.
- Real uninstall/reinstall and isolated Chrome Native Messaging test passed. See docs/development/rc1-acceptance.md.

## Beta 45 - Optional native browser status

- Added opt-in browser status reporting via Native Messaging; no listening network port or track metadata. Desktop Diagnostics shows recent reports.
- Per-user native host registration for Chrome and Edge; 208 Go, 12 browser, 10 update tests and installed binary protocol smoke test passed.
- Live browser installation and playback remain unverified; no cross-browser merged statistics or remote desktop control.

## Beta 44 - Graphical setup

- WinForms setup with startup choice, install/update, rollback and uninstall confirmation.
- Per-user Windows installed-apps registration and existing settings preservation.
- 206 Go test/subtest PASS entries, 10 signed update tests, GUI initialization and real GUI repair passed.
- Full live uninstall, fresh-machine tests and publisher signing remain pending.

## Beta 43 - Signed updater foundation

- Added RSA-signed manifest verification, version/architecture/hash validation, local/HTTPS update input, trusted local installer integration and installed rollback scripts.
- 206 Go tests and 10 update validation tests passed. Actual local rollback to Beta 42 and signed reinstall of Beta 43 passed using an ephemeral test key.
- Production signing key, feed and periodic automatic checks are not configured. HTTPS integration remains untested.

## Beta 42 - Audio enumerator reuse

- Reuse the audio endpoint enumerator on the dedicated COM worker thread; release on idle, rescan and shutdown, recreate after endpoint enumeration failure.
- Maintain existing polling intervals, ownership rules and ad classification.
- 206 Windows test/subtest PASS entries; installed and started successfully.
- Actual audible latency and comparative CPU improvement remain unverified.

## Beta 41 - Explicit recovery retry

- Retry explicit recovery for up to five seconds, at 250 ms intervals, only while protection is disabled; match journaled session identity and PID.
- Stop recovery on re-enable, preserve user-controlled mute safety.
- 204 Windows test/subtest PASS entries; installed and verified single-instance launch using the registered startup command.
- Real reboot and crash during an active ad still need live acceptance.

## Beta 40 - Windows startup approval fix

- Recognize Windows-disabled Run entries and show the actual startup status.
- Explicit enabling clears the disabled approval for AdShh only.
- Respect Windows-disabled startup on ordinary application launch.
- 203 Windows test/subtest PASS entries.

## Beta 38 - Audio priority and recovery

- Restore owned audio before due endpoint scans on music or disable; retry unresolved restoration after refresh.
- Scan new sessions immediately after fast cached mute at ad onset, even if cached sessions were active.
- Flush newly discovered mute ownership sooner and recalculate active session counts after deferred refresh.
- 195 Windows Go test/subtest PASS entries. Audible latency and crash recovery still need live acceptance.
- No classifier, visual or mascot changes.

## Beta 37 - Like target safety

- Require the original Spotify process, window and current track before saving or reporting success.
- Handle empty/minimized UI Automation bounds without conversion errors.
- 182 Windows Go test/subtest PASS entries; live add-to-Liked-Songs and ad latency still unverified.
- No design, audio classifier or mascot changes.

## Beta 32 — latency and recovery hardening

## Beta 33

- Spotify Liked Songs: recognizes the actual localized playlist button and checks the Liked Songs checkbox.
- When the track is already in a different playlist, only an explicitly unchecked Liked Songs checkbox is changed, then the explicit Done command is invoked and membership rechecked.
- No blind like toggles. Uncertain actions are not repeated.
- Windows integration has not yet been verified for this new executable.


- Strong ad evidence can mute cached Spotify sessions before device enumeration, including sessions previously inactive. Ambiguous titles still require the existing active-session rules.
- F1 latency records first confirmed owned active mute, not later endpoint scanning.
- Reject trailing JSON in crash-recovery journal.
- Browser preview 0.2 retains existing owned mute across a short unknown transition only; no new mute from unknown evidence, no blind user mute restoration. Actual browser timing is subject to throttling.
- Windows playback and Spotify likes still require live testing.

# Beta 31 — Consolidated Reliability

- Record daily ad blocks and observed quiet time, preserving historical totals.
- Add explicit recovery for journaled exact audio sessions after a crash.
- Confirm mute writes with mixer readback and report observed-signal-to-mute latency.
- Reuse the dashboard backbuffer; free it on hide.
- Include album identity in media commands; expire stale like feedback.
- Add local install/update/rollback kit and standalone Chrome/Edge preview.
- Unchanged desktop classifier, artwork and mascot. 164 Go checks and 3 Node checks passed; no actual Windows/browser acceptance test.

## 2.0.0-beta.30 — Confirmed audio intervals and restoration

- Count silence only between successful active-session mute observations, ignoring gaps over two seconds (sleep/stalls), failed mutes and stale ownership.
- Preserve previous block count and seconds, retain fractional milliseconds across blocks, checkpoint approximately every ten seconds during an ongoing mute and flush at block end/normal exit.
- Label the existing count as ad blocks, not individual ads. Do not reinterpret historical totals.
- Confirm restoration through mixer readback; avoid redundant writes to already-unmuted sessions. Retain existing retry logic.
- No changes to ad classification, detection timing, cover loading, mascot assets, flyout dismissal or player commands.
- Limitations: no crash watchdog yet; a forced kill may leave a session muted. The timing metric measures observed owned mute intervals, not a recording of audible sound. Windows manual acceptance remains required.

## 2.0.0-beta.29 — Flyout behavior and review

- Add visible-only foreground/outside-press dismissal fallback; retain the tray safety guard, modal dialogs, internal menu clicks and pointer capture.
- Preserve pending fresh, track-bound player commands after panel dismissal.
- Keep audio classification, mute ownership, artwork and mascot rendering unchanged.
- Document remaining release risks in docs/review-beta29.md. Real Windows acceptance is pending.

## 2.0.0-beta.28 — Context save

- Add a context-menu fallback for the uniquely identified current track in the foreground Spotify Now Playing bar.
- Open the menu via Shift+F10 only when the exact title control owns keyboard focus; invoke only explicit Liked Songs addition. Never invoke a generic library toggle.
- No retry after an uncertain mutation; no success check without explicit confirmation. Windows integration remains untested.

## 2.0.0-beta.27 — Safe save

- Remove modal prompt and shortcut injection.
- Reveal the matching Spotify window and retry explicit add only after known no-action outcome.
- Report unavailable controls inline without claiming a successful save.

## 2.0.0-beta.26 — Spotify Like fallback

- Recognize both title/artist orders and common separator/spacing variants.
- Use explicit Liked Songs UI Automation labels only; generic library membership is not proof of a like.
- When no action was attempted, offer the official Alt+Shift+B shortcut with explicit toggle confirmation. Verify current track, target window, focus and key state; never retry a potentially successful action.
- Show a check only on confirmed Liked Songs membership. Windows integration remains untested. Audio, artwork and mascot unchanged.

## 2.0.0-beta.25 — faster mute, single border and save track

- Classic mode mutes an active Spotify audio session immediately after classification; balanced mode retains its debounce.
- Existing audio sessions are muted before a due COM refresh; newly discovered sessions are muted in the same iteration. Spotify may still publish ad metadata late.
- Native DWM owns the outer border instead of a second custom outline.
- Experimental + control invokes an explicitly named Spotify Liked Songs button through Windows UI Automation only after matching the current track window title; confirmation is required for a checkmark. May need a visible Spotify window. No OAuth, no fake local likes.
- Approved mascot animation and cover retrieval unchanged. Windows runtime verification pending.

## 2.0.0-beta.24 — approved idle mascot

- Integrate the approved 16-frame GIF, 310 ms per frame, preserving the existing panel dimensions.
- Cache two PNG atlases; release on hide or disable. Original static hero remains as fallback.
- Audio and cover code unchanged; Windows runtime visual verification pending.

## 2.0.0-beta.23 — mascot toggle

- Show the missing mascot switch in the custom settings popup.
- Apply animation preference immediately and report atlas drawing status in F1.
- Preserve the original breathing asset and all audio/cover code. Windows runtime unverified.

## 2.0.0-beta.22 — continuous lossless breathing

- Original hero image remains stationary, with a localized lossless shoulder displacement patch.
- Four-second cosine cycle, 65 levels, existing 33 ms visible timer; no sprite switching on media transitions.
- Cache one atlas per visible session; release on hide or disable. Old event sprites remain in source but are not rendered.
- Audio and cover acquisition unchanged; Windows visual/performance verification pending.

## 2.0.0-beta.21 — persistent mascot state

- Preserve mascot state across panel hide/show; low-frequency hidden state sampling without decoding or painting.
- Avoid replaying an already observed ad and restarting sleep after reopening. Audio and artwork acquisition unchanged. Windows runtime unverified.

## 2.0.0-beta.20 — lower detection scheduling latency

- Faster protected metadata and audio session polling, wake on media classification changes.
- Millisecond timestamps recorded after audio action; detection rules unchanged.
- Windows audible onset and resource consumption unverified.

## 2.0.0-beta.19 — animated mascot

- Four embedded 16-frame sequences from approved previews, at 8 fps.
- One-shot ad reaction, sleep after 20 seconds of pause, sleep loop and wake transition.
- Persisted optional mascot animation, static original hero fallback, release active frame on hide.
- No detection, audio-session, cover acquisition or ad cue changes. Windows visual verification pending.

## 2.0.0-beta.18 — panel motion

- UI-only 180 ms switch animation, reversible without jumps.
- 240 ms reveal of newly loaded artwork, no old cover retained.
- Visible timer samples motion only; no background animation.
- Audio detection, cover acquisition and ad chime unchanged.

## 2.0.0-beta.17 — smooth timeline and optional ad chime

- UI timeline correction independent of detection, 33 ms visible sampling, immediate track changes and major seeks.
- Original 320 ms quiet PCM chime, triggered once on existing successful mute-block transition; optional persisted menu switch.
- No detection, audio-session or artwork changes.
- Windows playback and perceived smoothness require manual verification.

## 2.0.0-beta.16 — roomier panel

- Keep 352 DIP width and original hero; increase height from 456 to 502 DIP.
- Increase protection and statistics card heights, enlarge cover to 56 DIP, separate timeline and playback controls, add footer space. Synchronize input regions.
- No changes to detection, audio session handling, settings or artwork loading. Windows UI runtime not tested here.

## 2.0.0-beta.15 — native WinRT cover worker

- Embedded read-only Go WinRT ABI worker uses Windows DLLs and IStream rather than PowerShell for the primary thumbnail path. It runs in a separate instance before startup/mutex/audio initialization, with an inherited output pipe and timeout.
- Read bounded streams, including short chunks; normalize JPEG/PNG/GIF and uncompressed 24/32-bit BMP to <=256 px PNG. Preserve identity validation and previous fallbacks.
- F1 reports native stage/HRESULT and byte counts; no track names or artwork stored in the diagnostic status.
- Detection, mute/restore, media metadata bridge, settings and layout unchanged. Linux tests, race tests and Windows x64 cross-build passed; actual WinRT operation on Windows remains unverified.

## 2.0.0-beta.14 — direct artwork retrieval

- Independent cover worker first reads the original thumbnail without Windows bitmap conversion; falls back to WinRT imaging for unsupported or oversized images.
- Retain identity checks and validated images. F1 reports raw retrieval, imaging and GDI+ render status separately.
- No changes to the classic detection engine, audio session handling or autostart. Live Windows artwork remains unverified.

## 2.0.0-beta.13 — original detection behavior restored

- Compared the actual 1.4 RC, 1.6 and Beta 12 source. Restored advertiser-only window title priority over neutral Spotify chrome.
- Classic compatibility mode enabled once on upgrade or fresh install; later explicit choices persist. Other settings and counters remain unchanged.
- Classic mode retains a mute for up to 3.75 seconds from the first unknown observation while audio is active, like six 750 ms observations in 1.4. Unskippable media metadata alone no longer prematurely confirms music in this mode.
- Keeps explicit media ad detection, modern ownership-based Core Audio mute restoration, interface and artwork pipeline.
- Regression tests reproduce title-selection and transition failures. Live Spotify playback and Windows audio-session behavior remain unverified. Classic heuristics can falsely mute music.

## 2.0.0-beta.12 — isolated artwork pipeline

- Artwork retrieval is independent of the playback/detection bridge; no image reads in the metadata poll.
- The isolated WinRT imaging worker converts supported codecs to bounded 256 px PNGs; validates image contents before accepting them and matches source, title, artist and album before publishing.
- Visible panel only, bounded worker duration, retry backoff, no network/credentials. F1 reports artwork stage, backend and attempts.
- Optional C++/WinRT backend source and x64 build script included. The distributed cross-compiled binary uses the separate Windows PowerShell/WinRT imaging backend; the native helper has not been compiled or run here.
- Windows/Spotify live artwork delivery remains unverified. If Spotify exposes no thumbnail, the record placeholder remains.

## 2.0.0-beta.11 — branded advertisement detection

- Recognize short self-branded Spotify commercials with disabled skip controls; the reported Netflix / Netflix case is covered even if the client exposes seeking.
- Recognize the Russian advertisement label «Объявление» when exposed as a playback title.
- Regression tests reproduce the reported metadata and verify restoration on normal music; Windows playback remains unverified. Short same-name unskippable tracks may be misclassified.

## 2.0.0-beta.10 — presentation efficiency

- Sample visible presentation state on the existing UI timer and redraw only when its visible data changes; avoid redundant redraws for identical paused snapshots or subpixel timeline changes.
- Expired media metadata now invalidates the displayed player even if the media bridge stops replying. External volume and live quiet-time updates are included in the presentation key.
- Stop presentation sampling when hidden; audio detection and startup behavior remain unchanged. Actual CPU savings and runtime appearance require Windows verification.

## 2.0.0-beta.9 — settings resilience

- Recover the previous valid settings and counters from a local backup when the primary file is missing or malformed.
- Report settings load source in F1 and attempt a bounded final save during Windows end-session.
- Preserve ad detection, startup registration, media bridge, layout and original artwork from Beta 8.
- Windows shutdown and Spotify behavior remain pending live validation.

## 2.0.0-beta.8 — media feedback and diagnostics

- Show a compact reason when seeking is unavailable or Spotify declines a seek. Reject invalid non-finite playback durations.
- Reuse the Go UI artwork cache across polls; request artwork again when the track identity changes or the cache is missing. No external service.
- F1 includes media bridge state, query/parse errors, timeouts and command queue drops, with no track names.
- Preserve Beta 7 detection, startup registration, mascot and layout. Real Windows media behavior still requires validation.

## 2.0.0-beta.7 — detection priority and stable startup

- Fresh explicit Spotify media ads now outrank stale music window titles. Recognize standalone `Ad` metadata only without an artist, preserving ordinary songs named `Ad`.
- When startup is enabled, register a stable `%LOCALAPPDATA%\AdShh\AdShh.exe` copy, update it on a manual version launch, and report migration errors. Preserve disabled startup settings and Windows startup policy. A background duplicate exits silently; manual launches open the panel.
- F1 exports the latest 64 distinct detection states to `%APPDATA%\AdShh\diagnostics.txt` on request, without track names or network requests. Registry diagnostics distinguish missing/legacy/stable startup targets.
- Existing Spotify Free heuristic, audio-session implementation, layout and original artwork remain unchanged. Live Windows ad detection and login startup still require runtime validation.

## 2.0.0-beta.6 — ad detection hotfix

- Recognize the observed Swedish Spotify promotional metadata (`Reklamfri musik.` / `Spotify`) and selected exact equivalents, only from a fresh playing Spotify media session.
- Normal playing media metadata can establish music history when the window title is generic. Preserve explicit window ad detection and existing compatibility settings.
- F1 reports window and media classification, active sessions, and session mute ownership without recording track names.
- Keep layout, artwork, media commands and Core Audio code unchanged. Actual live advertisement handling on Windows requires verification.

## 2.0.0-beta.5 — media bridge repairs

- Keep seek gestures valid across duration corrections on the same track; retain identity and capability checks. Seek requests tolerate a short artwork read delay and remain valid after the panel is dismissed.
- Clamp requested playback ticks to a valid reported seek range. Record accepted, declined, unsupported, invalid timeline, track changed and command error outcomes in diagnostics.
- Read thumbnails with a bounded .NET stream path plus the existing WinRT DataReader fallback; cleanup cannot invalidate a successful read. Do not start thumbnail reads during playback commands.
- F1 reports artwork acquisition state, seek capability and last seek response. Actual Spotify/Windows results remain to be confirmed; no online artwork service or account required.
- Preserve Beta 4 layout, embedded mascot, detector and Core Audio code.

## 2.0.0-beta.4 — breathing room

- Expand the native panel from 328 × 400 to 352 × 456 DIP; use 20 DIP side margins and 10 DIP card gaps.
- Increase card padding and separate player metadata, timeline and controls.
- Align footer volume and sound controls; update hit geometry and regression tests.
- Preserve original artwork bytes and audio detection.

## 2.0.0-beta.3 — artwork and visual details

- More visible settings button and larger artwork tile with intentional record placeholder.
- Bounded artwork decoding supports JPEG, PNG and GIF. Report missing thumbnails, stream failures, partial reads and invalid payloads in F1 diagnostics without track titles.
- Original hero and audio detector unchanged. Windows runtime artwork availability remains unverified.

## 2.0.0-beta.2 — screenshot-driven refinement

- Compact settings panel when the dashboard is open (278×258 DIP); independent tray menu keeps status and count (278×349 DIP).
- Lighter typography, more breathing room in statistics, simplified sound settings button and a softer lower hero fade.
- Retain album artwork for the same track across hidden-panel polls; retry unavailable thumbnails at five-second intervals while the panel is visible.
- Preserved original mascot composition, detector and Core Audio monitor. Native Windows compositor shadow unchanged.
- Runtime validation of Beta 2 and actual thumbnail availability remain outstanding.

## 2.0.0-beta.1 — private test build

- Live quiet-time counter; fractional seconds no longer rounded up to one per ad. Saturating aggregate counters.
- Numeric volume level; refined slider geometry and hit area.
- Distinct warning states for mute failure and sound restoration.
- Transient media bridge errors retain prior metadata only until its original freshness deadline; a missing Spotify session clears it.
- Reject invalid media positions and future timestamps.
- Updated version resources, release notes, and verification checklist.
- Original artwork and detector classification retained. Windows runtime tests remain outstanding.

## 2.0.0-alpha.10 — Playback details

- Smooth, locally extrapolated playback progress, bounded by the fresh Spotify snapshot and disabled while paused.
- Repeat-one indicator follows the documented Windows MediaPlaybackAutoRepeatMode enumeration.
- Keyboard navigation skips unavailable controls; rounded focus underline.
- Menu rows require matching press and release and display a pressed state.
- No change to hero art or audio detection. Windows runtime visual testing remains pending.

## 2.0.0-alpha.9 — Control feedback

- Real pointer capture for seek and volume, with live preview and commit on release.
- Pressed states for player, protection, menu and sound controls.
- Cancel gestures if focus/capture is lost; reject a seek after track changes.
- Sound settings button accurately describes its action.
- Hero, palette, dimensions and audio engine retained.

## 2.0.0-alpha.8 — Typography and interaction

- Native text measurement and adaptive readable font sizes for metadata, status, statistics and menu rows.
- Single-line track metadata, grouped ad counts, and contextual playback caption.
- Hover feedback for slider thumbs and visually grouped menu status rows.
- Original hero and audio engine unchanged.

## 2.0.0-alpha.7 — Player alignment and detail

- Evenly spaced playback controls with matching pointer hit areas.
- Seek and volume sliders share their rendering geometry with input handling, including endpoints.
- Center-cropped, anti-aliased rounded album artwork (when provided by Spotify), no stretched rectangles.
- Clearer live protection captions, distinct player/stat surfaces, quieter hover feedback, contextual volume icon and sound settings chevron.
- Original hero asset and audio detection/bridge/volume worker preserved. Windows runtime visual checks still pending.

## 2.0.0-alpha.6 — Atelier surface refinement

- Dark matte hero backdrop with the existing mascot preserved and a soft lower transition.
- Subtle native gradient surfaces; differentiated protection states, clearer text and stats.
- Refined track typography, slimmer sliders, aligned duration, settings surfaces.
- New tests for state presentation and text contrast. No change to ad detection or media control logic. Windows runtime visual verification pending.

## 2.0.0-alpha.5 — Atelier interaction polish

- Custom rounded settings flyout with consistent typography, toggles, keyboard navigation and monitor-aware side placement.
- Legacy owner-drawn menu retained as fallback if the custom window cannot open.
- Softer hover feedback and improved secondary text readability; original mascot and layout retained.
- Windows runtime visual and focus validation pending.

## 2.0.0-alpha.4 — UI polish

- Unified vector-authored icon family, transparent per-state assets, DPI-aware raster sizes and bounded cache.
- Smoother card curves and slider geometry; clearer playback and menu glyphs.
- Original hero illustration, layout and ad detection unchanged.
- Windows runtime visual validation pending.

# Changelog

## 2.0.0-alpha.2 — Detection hotfix

- Hidden Spotify window fallback; explicit fresh media-session ad signals in background.
- Reassert owned mutes if changed; run volume operations after detection.
- Show detection/audio-session errors in the panel. Windows playback verification pending.

## 2.0.0-alpha.1 — Atelier
- New native tray UI, embedded original mascot art and restrained palette.
- Experimental targeted GSMTC media bridge, capability-gated controls and metadata.
- Spotify-only volume controls (x64/x86), system sound settings shortcut.
- Keyboard focus, shared hit regions, command freshness and identity checks.
- No changes to detector or mute gate. Runtime verification pending.


## 1.8.0-beta.1 — tray flyout

- Compact 328 × 264 logical-pixel panel, no caption or taskbar button.
- Anchored to the notification icon using Shell_NotifyIconGetRect, with fallback positioning.
- Monitor work-area clamping, DPI scaling and tests for taskbar placement.
- Focus-loss dismissal, compact statistics and overflow menu; hidden startup after first launch.
- Audio detection engine unchanged. Runtime flyout behavior still requires real Windows testing.

## 1.7.0-beta.1 — stability

- Background, coalesced settings persistence and final flush on orderly exit.
- Wake-from-sleep audio/process rescan and reset of detection on complete Spotify process replacement.
- Tray registration retry and dashboard fallback when the tray is unavailable; keyboard shortcuts and context menu.
- Correct sign-extended predefined registry handle and shared icon ownership.
- Diagnostic maximum cycle duration and mute/restore attempt failure counts; restoration status takes priority.
- Added persistence worker unit tests; Windows runtime behavior remains unverified.

## 1.6.0-beta.1 — public-release preparation

- Balanced detection: arbitrary advertiser-like titles no longer automatically mute music. Optional compatibility mode retains older heuristic and warns before enabling.
- More localized ad indicators, boundary matching and explicit-ad priority across Spotify windows.
- Adaptive idle polling; immediate audio session refresh on process-set changes; Spotify process history reset only after all known processes disappear.
- Stable endpoint/session-instance ownership; unidentified and expired sessions are skipped. Normal exit and Windows session shutdown request audio restoration. No automatic crash-time override of user mute settings.
- English and Russian UI with Windows UI language default and tray override. Diagnostic report omits track titles and includes settings-save status.
- Safer DLL resolution from Windows system directory; settings written via temporary files with error reporting; startup lock failures stop launch.
- DPI API fallbacks and initial fit to desktop work area. Embedded icon, asInvoker manifest and Windows version resources for x64, ARM64 and x86.
- Source package with CI configuration, bilingual documentation, integrity hashes and release gates.

## 1.5 Beta

- Native title-change wakeups and 40 ms fallback polling; immediate explicit-ad detection; cached audio sessions.

## 2.0.0-alpha.3
- Native owner-drawn dark tray menu with state icons and DPI-aware rows.
- Original mascot reframed and blended into the hero area.
- No changes to the alpha.2 ad detection/audio engine.
- Windows runtime verification pending.
