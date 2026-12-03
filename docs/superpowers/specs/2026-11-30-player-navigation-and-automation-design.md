# Player Navigation and Automation Design

## Goal

Refine the music app's navigation and player layout, add a customizable theme accent, consolidate desktop-lyrics controls in settings, and let users configure timed automatic expansion of a remembered or fixed Now Playing pane.

## Confirmed User Requirements

- The library sidebar has a collapse option. When collapsed, its navigation icons move into one horizontal row at the top-left of the main content area.
- Settings are an in-app page, not a separate settings window/pop-up.
- The player dock spans the complete application window, including the sidebar region, and distributes its left, center, and right sections across that width.
- The right side of the player dock contains only queue, cast, and volume controls. Desktop lyrics moves into settings with its detail controls.
- Theme settings retain preset colors and add a validated custom HEX color.
- A setting controls how many minutes of playback elapse before Now Playing expands, and another controls which pane is opened.
- The pane choice offers exactly two modes: follow the last-used pane, or always use a fixed pane selected in settings.
- The available panes are lyrics, rhythm (律动), queue (待播清单), and song selection (选歌).
- The app persists the last-used pane across restarts.

## Design

### Navigation and settings

Replace the current binary sidebar visibility behavior with an explicit expanded/collapsed navigation state. Expanded mode keeps the existing vertical rail. Collapsed mode frees its width and renders the navigation icons in a compact horizontal row at the top-left of the content region. Persist the choice in platform preferences.

Move the plugin settings content into a route inside the main window. The settings page must remain reachable from the navigation/header without opening the native settings window. Preserve the host-provided general settings (startup, autoplay, appearance, and desktop-wide controls) in this in-app page; the native SettingsWindow role should forward to or become redundant with the same page rather than maintain a second settings implementation.

### Full-width Dock player

Render the dock as an overlay owned by the full-window root, not by the content column. Use a shared root-level bottom inset so both the navigation rail and page content reserve room. Keep song information at the left, transport and progress at the center, and the three approved right-side controls at the right. Remove the desktop-lyrics button from the dock. Do not expose the equalizer in the dock; keep it in audio settings.

### Theme accent

Persist a theme color value in the plugin's existing preferences. Keep the six preset choices and add custom HEX entry. Parse and validate custom input before applying it; invalid text must not replace the last valid color. Apply the selected accent consistently to both the main and settings views, derive hover/pressed/selection/glow colors from it, and choose readable foreground text. Preserve the red heart/like color independently.

### Timed Now Playing expansion

Add persistent playback preferences for the elapsed-playback threshold, pane-selection mode (`last` or `fixed`), and fixed pane value. Default the timer off. When enabled, accumulate only actual playing time; pause, stop, track changes, or closing Now Playing reset the current-track timer. Trigger at most once per track. In `last` mode, open the persisted last-used pane; in `fixed` mode, open the configured pane. Reset the trigger on a new track. Persist pane changes whenever a user selects a tab and restore the pane on next launch.

### Desktop lyrics settings

Move the existing desktop-lyrics visibility toggle from the dock into settings and expose the supported detail controls: lock/click-through state, translation display, font family, size, and color. Use existing host capabilities and existing desktop lyrics APIs; do not introduce new host protocol fields unless a required control is not exposed.

## State and Persistence

- Navigation collapse state and custom accent live with the existing plugin preferences.
- Timed auto-expand threshold, pane mode, fixed pane, and last-used pane are persisted in the shared app settings because playback and the main player view outlive the Feiniu settings route.
- Use validated enums for pane mode and pane id, and clamp/validate the duration before persistence.
- Existing settings files with missing fields retain current behavior: expanded sidebar, preset green accent, timer disabled, and last-pane mode.

## Error Handling and Accessibility

- Invalid HEX values show inline validation and keep the previous applied color.
- Native SettingsWindow invocations navigate to the in-app settings route instead of showing duplicate settings content.
- Every icon-only navigation/player control retains an accessibility label and tooltip.
- Timer state must not cause continuous animation frames while paused; schedule a single delayed redraw for the remaining threshold.

## Testing

- Unit-test custom HEX parsing, pane-mode validation, duration validation, and playback-time accumulation/reset behavior.
- UI-test sidebar collapse/navigation, dock actions, settings navigation, and pane choice actions only where they change real app state; do not assert static label inventories.
- Test that the desktop-lyrics dock action is absent behaviorally by verifying settings owns the same toggle path, while visual inspection covers layout.
- Run the plugin tests and `go test ./internal/...`, build the root app, run `go tool mygo vet .`, and visually inspect the test build including the settings page and collapsed navigation.

## Scope Boundaries

- No unrelated playlist or streaming behavior changes.
- No new external dependencies.
- Do not change the actual audio-player engine or the window-manager fullscreen API.
