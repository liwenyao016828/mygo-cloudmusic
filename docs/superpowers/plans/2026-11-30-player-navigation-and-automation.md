# Player Navigation and Automation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move Feiniu settings into the main page flow, refine navigation and the full-width player dock, add custom theme accents, and persist/configure timed Now Playing pane expansion.

**Architecture:** Keep provider-specific navigation, palette, and display state in `third_party/fnmusic`; keep playback-wide choices and the elapsed-playing timer in the host app's shared settings/player lifecycle. Reuse the SDK desktop-services surface for supported lyric controls, and extend its protocol only if host settings must be surfaced inside the in-app page. Implement in four testable slices, with navigation/settings first and the timer last.

**Tech Stack:** Go 1.27.4, MyGo v0.10.0 UI, fnmusic plugin module, pluginapi/protocol bridge, `ui.NewTester`.

**Spec:** `docs/superpowers/specs/2026-11-30-player-navigation-and-automation-design.md`

## Global Constraints

- No new external dependencies.
- Existing settings files with missing fields retain current behavior: expanded sidebar, preset green accent, timer disabled, and last-pane mode.
- Invalid HEX values show inline validation and keep the previous applied color.
- Timer state must not cause continuous animation frames while paused; schedule a single delayed redraw for the remaining threshold.
- Every icon-only navigation/player control retains an accessibility label and tooltip.
- Do not change the actual audio-player engine or the window-manager fullscreen API.
- Do not revert or commit the user's pre-existing dirty worktree changes.

---

## File Map

- `third_party/fnmusic/preferences.go`, `runtime.go`: persist provider UI preferences (navigation collapse, selected custom/preset accent).
- `third_party/fnmusic/home.go`, `navigation.go`, `main_window.go`, `menu.go`, `window.go`: in-window settings route, horizontal collapsed navigation, and native settings forwarding.
- `third_party/fnmusic/settings.go`, `settings_view.go`, `desktop_lyrics.go`: provider and host settings controls, including desktop lyrics.
- `third_party/fnmusic/widgets.go`, `page_layout.go`, `library_collections.go`, `player.go`, `track_view.go`, `card_view.go`, `discover_page.go`, `page_skeleton.go`: shared palette, layout insets, and full-width Dock rendering.
- `third_party/fnmusic/*_test.go`: preference validation and UI behavior tests.
- `internal/app/settings.go`, `playback_services.go`, `plugin_rpc.go`, `plugin_window.go`, `app.go`: shared persisted Now Playing automation/pane state, bridge settings to the plugin root, and forward settings-window requests to the in-app page.
- `internal/app/*_test.go`: timer and shared-setting behavior tests.
- `internal/app/plugin_manager.go`: apply the selected plugin theme consistently if the host wrapper overrides accent tokens.
- `docs/superpowers/specs/2026-11-30-player-navigation-and-automation-design.md`: update only if implementation discovery requires a design change approved by the user.

---

### Task 1: Navigation and In-Page Settings

**Files:**
- Modify: `third_party/fnmusic/preferences.go`, `runtime.go`, `home.go`, `navigation.go`, `main_window.go`, `menu.go`, `window.go`, `settings.go`, `settings_view.go`
- Modify: `internal/app/plugin_window.go`, `internal/app/platform_host.go`, `internal/app/plugin_rpc.go` only if needed to expose host settings/navigation safely
- Test: `third_party/fnmusic/navigation_test.go` (create)
- Test: `internal/app/plugin_window_test.go` (extend only for settings forwarding behavior)

**Interfaces:**
- Add `SidebarCollapsed bool` and matching `RuntimeAdapter.SidebarCollapsed() bool` / `SetSidebarCollapsed(bool)`; migrate `SidebarHidden` JSON values so old `true` becomes collapsed without breaking old profiles.
- Add an in-app `PageSettings` route and `openSettingsPage()` navigation action.
- The native `SettingsWindow` action routes to `PageSettings`; it must not render a second independent copy.
- Collapsed mode uses the freed sidebar width and lays the existing three navigation actions horizontally at the main content's top-left.
- The in-page settings page must include host general settings as well as provider settings. If the existing SDK surface cannot provide a host setting, add the smallest typed field/control bridge through `pluginapi.DesktopSettings`, its protocol DTO/serialization, and host implementation; do not expose arbitrary host internals.

- [ ] **Step 1: Write a failing collapse interaction test**

Create `navigation_test.go` using `ui.NewTester`. Click the labeled collapse control and assert `home.sidebarCollapsed` changes and the runtime preference records the same state. Verify expanding restores the vertical navigation state. Do not assert static nav labels.

- [ ] **Step 2: Run the focused test and verify RED**

Run from `third_party/fnmusic`: `D:\codex\mygo-cloudmusic\.cache\go\Go\bin\go.exe test . -run TestSidebarCollapsePersists -count=1`.
Expected: compile/test failure because the collapsed-state behavior is not implemented.

- [ ] **Step 3: Implement the persisted collapse state and horizontal navigation**

Replace the binary hidden behavior with `SidebarCollapsed`, preserving JSON migration. Render the horizontal navigation row at the main content's top-left only when collapsed; maintain stable unique keys and accessible names.

- [ ] **Step 4: Test navigation to settings from both entry points**

Extend UI tests to invoke the settings action and assert `home.route.Page == PageSettings`; add a host-window test proving the native settings request forwards to the same page instead of opening duplicate content.

- [ ] **Step 5: Move settings content into the page and verify**

Render provider and host settings in one in-app page. Keep the `SettingsWindow` registration for compatibility but forward its open action to the main window route. Run plugin tests and `go test ./internal/app -run 'Test.*Settings' -count=1`.

---

### Task 2: Preset and Custom Theme Accent

**Files:**
- Modify: `third_party/fnmusic/preferences.go`, `runtime.go`, `widgets.go`, `main_window.go`, `settings.go`
- Test: `third_party/fnmusic/theme_color_test.go` (create)

**Interfaces:**
- Store a normalized accent string in plugin preferences; preset IDs remain `green`, `blue`, `red`, `orange`, `purple`, `pink`, and a custom HEX value is stored as `#RRGGBB`.
- Add pure helpers `parseThemeColor(string) (ui.Color, bool)` and `normalizedThemeColor(string) (string, bool)`.
- Invalid custom input never changes the applied preference or palette.

- [ ] **Step 1: Write failing parser tests**

Test six-digit `#RRGGBB`, accepted shorthand if deliberately supported (otherwise reject it), invalid characters, missing `#`, and unsupported lengths. Test normalization as a value, not a UI label.

- [ ] **Step 2: Run theme parser tests and verify RED**

Run from plugin module: `D:\codex\mygo-cloudmusic\.cache\go\Go\bin\go.exe test . -run TestParseThemeColor -count=1`.
Expected: parser is undefined or tests fail on missing cases.

- [ ] **Step 3: Implement parser and persist/apply the selected accent**

Use the stored accent to override `Theme.Accent`, `AccentHover`, `AccentPressed`, `AccentText`, `Focus`, and `Selection` before palette construction. Derive the hero glow from the chosen color and keep the like color red.

- [ ] **Step 4: Add preset and custom controls with validation**

Keep six swatches; add a labeled custom HEX input and apply action. Keep the last valid color active if input is invalid, and show an inline error. Ensure settings window/page receives an invalidation after changes.

- [ ] **Step 5: Verify parser and preference behavior**

Run `go test ./... -run 'Test(ParseThemeColor|ThemeColorPreference)' -count=1` from the plugin module and visually inspect light/dark palettes with at least one light and one dark preset plus a custom value.

---

### Task 3: Full-Window Dock and Desktop Lyrics Controls

**Files:**
- Modify: `third_party/fnmusic/main_window.go`, `player.go`, `page_layout.go`, `track_view.go`, `card_view.go`, `discover_page.go`, `page_skeleton.go`, `settings.go`, `settings_view.go`, `desktop_lyrics.go`
- Test: `third_party/fnmusic/player_bar_test.go` (create or extend existing relevant UI tests)

**Interfaces:**
- Move `playerBar` from the content-column scope to the full-window root overlay.
- Root content receives a shared bottom inset so both sidebar and page content avoid the Dock.
- The Dock's right group exposes only queue, cast, and volume. Desktop lyrics visibility and details move into settings; equalizer remains in audio settings and is not in the Dock.
- Reuse `DesktopLyricsState`, `ToggleDesktopLyrics`, `ToggleDesktopLyricsLock`, `SetDesktopLyricsStyle`, `LyricsSettingsServices`, `TaskbarLyricsFontServices`, and SDK desktop lyric controls where supported.

- [ ] **Step 1: Write a failing player action test**

Use the plugin test host and `ui.NewTester` to click the queue control and verify the current route/pane becomes the queue pane. Verify clicking the Dock's lyric-related route control is no longer part of the Dock action path, while the settings desktop-lyrics toggle calls the host service.

- [ ] **Step 2: Run the focused UI test and verify RED**

Run from plugin module: `D:\codex\mygo-cloudmusic\.cache\go\Go\bin\go.exe test . -run TestPlayerBarActions -count=1`.
Expected: the existing Dock arrangement does not satisfy the new host-call/state assertions.

- [ ] **Step 3: Move Dock rendering to the full-window root overlay**

Render one absolute Dock from the root after the sidebar/content row. Keep its left song information, center transport/progress, and right queue/cast/volume controls distributed across full window width. Remove desktop lyrics from this right group. Move page/sidebar bottom insets to a root helper to prevent occlusion.

- [ ] **Step 4: Move desktop lyrics and detailed settings into the settings page**

Add visibility and lock controls, translation, font family, font size, and color controls, using existing capability interfaces. Avoid modifying host desktop-lyrics settings outside supported APIs.

- [ ] **Step 5: Run focused tests and visually inspect**

Run plugin tests with `-count=5` for new UI tests and `go test ./internal/... -count=1`. Visually inspect full-width Dock with expanded and collapsed navigation, plus desktop lyric settings.

---

### Task 4: Remembered Pane and Timed Auto-Expansion

**Files:**
- Modify: `internal/app/settings.go`, `playback_services.go`, `plugin_rpc.go`, `plugin_window.go`, `app.go`
- Modify: `third_party/fnmusic/main_window.go`, `nowplaying.go`, `playback_fullscreen.go`, `settings.go`, `window.go`
- Test: `internal/app/now_playing_automation_test.go` (create)
- Test: `third_party/fnmusic/nowplaying_preferences_test.go` (create)

**Interfaces:**
- Persist host settings: `AutoExpandMinutes int`, `AutoExpandMode string` (`last` or `fixed`), `AutoExpandPane string`, `LastNowPlayingPane string`.
- Valid pane IDs map the existing implementation: `lyrics`, `rhythm` (`paneStage`), `queue` (`paneQueue`), and `selection` (`paneWall`). Invalid stored IDs fall back safely to lyrics.
- Add an injectable `playbackTimer` value with pure `Advance(elapsed, playing, trackID)` and `Reset(trackID)` semantics so timer logic is independent of wall clock.
- Timer defaults disabled; playing duration accrues only while playback is active, resets on track change/stop/manual close, and triggers once per track. A delayed redraw is scheduled only while playing.
- Pane selection persists through the shared host settings callback and is restored at adapter startup.

- [ ] **Step 1: Write failing validation and timer tests**

Test valid/invalid pane modes and pane IDs, threshold boundaries, paused-time exclusion, track-change reset, reset on stop/close, and single-trigger behavior. Use synthetic durations; do not read wall clock.

- [ ] **Step 2: Run focused timer tests and verify RED**

Run from root: `D:\codex\mygo-cloudmusic\.cache\go\Go\bin\go.exe test ./internal/app -run TestPlaybackTimer -count=1`.
Expected: new timer API is undefined or behavior assertions fail.

- [ ] **Step 3: Implement persisted host preferences and pure timer state**

Add validated fields and a timer value in host playback lifecycle. Export only typed settings needed by the plugin through the existing desktop settings bridge; update protocol serialization if required. Timer state must reset deterministically on playback events.

- [ ] **Step 4: Persist the last-used pane and implement both target modes**

On every `choosePane`, persist the mapped pane ID. On startup restore that pane. In `last` mode choose the remembered pane; in `fixed` mode choose `AutoExpandPane`. Add the settings controls for threshold, mode, and fixed pane, with the pane selector enabled only in fixed mode.

- [ ] **Step 5: Add delayed redraw and one-shot expansion**

While playing and the timer is enabled, schedule a single `After` for the remaining time. On expiry open Now Playing on the resolved pane; pause does not accrue time, a new track resets the trigger, and closing the view cancels/resets the current timer.

- [ ] **Step 6: Verify end-to-end behavior**

Run `go test ./internal/... -count=1`, plugin `go test ./... -count=1`, root `go build ./...`, and `go tool mygo vet .`. Exercise both target modes, app restart pane restoration, pause/resume timing, one-shot-per-track behavior, and disabled timer in `ui.NewTester`/host tests; inspect the live test build.

---

## Plan Self-Review

- **Spec coverage:** navigation collapse (Task 1); in-page and host settings (Task 1); preset/custom accent and validation (Task 2); full-window Dock and desktop lyrics controls (Task 3); right-side button policy (Task 3); pane persistence and both auto-expand modes (Task 4); timer validation and no busy frame loop (Task 4); accessibility and visual QA (Tasks 1–4).
- **Placeholder scan:** no TBD/TODO instructions; SDK/protocol extension is conditional on verified API coverage and must remain typed/minimal.
- **Type consistency:** pane strings are explicitly mapped to existing integer pane constants; settings fields use integer minutes and validated strings; timer methods use synthetic `time.Duration` input rather than wall-clock reads.
