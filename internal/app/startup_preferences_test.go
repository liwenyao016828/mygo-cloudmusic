package app

import (
	"context"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"

	"github.com/waygu-music-plugin/fnmusic"
	"waygu-music/internal/builtin"
)

// Turning on automatic playback resumes the restored queue instead of leaving it paused.
func TestAutoPlayResumesRestoredSession(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"autoPlayOnStart":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	session := `{"queue":[{"id":7,"name":"先前的歌","dt":180000,"src":"owner"}],"order":[0],"at":0,"position":48000}`
	if err := os.WriteFile(filepath.Join(dir, "session.json"), []byte(session), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp()
	a.settings = loadSettings()
	var continuity pluginapi.PlaybackContinuity
	a.platformRegistrations = []pluginapi.Registration{testRegistration("owner", func(s pluginapi.Startup) pluginapi.Adapter {
		s.RegisterLifecycle(pluginapi.Lifecycle{Activate: func(_ context.Context, c pluginapi.PlaybackContinuity) {
			continuity = c
		}})
		return testStreamAdapter{id: "owner"}
	})}
	if !a.initPlatformState() {
		t.Fatal("no active plugin was loaded")
	}
	a.activatePlatformView()
	defer a.deactivatePlatformView(false)
	a.pl.ResolveStream = func(ctx context.Context, _ *pluginapi.Track, _ string) (*pluginapi.Stream, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	a.pl.ResolveLyrics, a.pl.Artwork = nil, nil
	defer a.pl.Reset()
	s, ok := continuity.LoadSession()
	if !ok {
		t.Fatal("saved session was not offered on startup")
	}
	a.startupRestore = true
	continuity.Restore(s)
	if current := a.pl.Current(); current == nil || current.ID != 7 || !a.pl.Playing() {
		t.Fatalf("automatic playback did not resume the saved queue: %v, playing=%t", current, a.pl.Playing())
	}
	if a.pl.Position() != 48*time.Second {
		t.Fatalf("automatic playback lost the saved position: %v", a.pl.Position())
	}
}

// The built-in plugin restores its saved queue on a cold start, and automatic playback starts it.
func TestBuiltinAutoPlayResumesSavedSession(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"autoPlayOnStart":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	session := `{"queue":[{"id":7,"name":"先前的歌","dt":180000,"src":"fn"}],"order":[0],"at":0,"position":48000}`
	if err := os.WriteFile(filepath.Join(dir, "session.json"), []byte(session), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp()
	a.settings = loadSettings(builtin.Platforms()...)
	a.platformRegistrations = builtin.Platforms()
	a.startupRestore = true
	if !a.initPlatformState() {
		t.Fatal("no active plugin was loaded")
	}
	a.pl.ResolveStream = func(ctx context.Context, _ *pluginapi.Track, _ string) (*pluginapi.Stream, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	a.pl.ResolveLyrics, a.pl.Artwork = nil, nil
	defer a.pl.Reset()
	a.activatePlatformView()
	defer a.deactivatePlatformView(false)
	a.platformReady(true)
	current := a.pl.Current()
	if current == nil || current.ID != 7 || !a.pl.Playing() {
		t.Fatalf("automatic playback did not resume the saved queue: %v, playing=%t", current, a.pl.Playing())
	}
	if a.pl.Position() != 48*time.Second {
		t.Fatalf("automatic playback lost the saved position: %v", a.pl.Position())
	}
}

// Startup preferences are persisted and exposed as tray checkboxes.
func TestStartupPreferencesTrayToggles(t *testing.T) {
	stubLoginShortcut(t, func(bool) error { return nil })
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	a := newTestApp()
	a.settings = loadSettings()
	a.managedPlugins = map[string]*managedPlugin{}
	a.localPlugins = map[pluginapi.ID]*localPlugin{}
	a.applyTrayPreferences(true, true)
	if !a.settings.LaunchAtLogin || !a.settings.AutoPlayOnStart {
		t.Fatalf("startup preferences were not saved: %+v", a.settings)
	}
	menu := a.trayMenu()
	clickMenuAction(t, menu.Items(), "开机启动")
	clickMenuAction(t, menu.Items(), "启动后播放音乐")
	if a.settings.LaunchAtLogin || a.settings.AutoPlayOnStart {
		t.Fatalf("tray checkboxes did not turn off startup preferences: %+v", a.settings)
	}
}

// Restoring a session after startup must not start playback just because the preference is on.
func TestAutoPlayOnlyAppliesAtStartup(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	a := newTestApp()
	a.settings = loadSettings()
	a.settings.AutoPlayOnStart = true
	a.pl.Cue([]pluginapi.Track{{ID: 7, Source: "owner"}})
	a.finishStartupRestore()
	if a.pl.Playing() {
		t.Fatal("a later session restore started playback")
	}
}

// The settings window offers the startup preferences below the plugin's own settings.
func TestSettingsWindowShowsStartupPreferences(t *testing.T) {
	var shortcutEnabled bool
	stubLoginShortcut(t, func(enabled bool) error { shortcutEnabled = enabled; return nil })
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	a := newTestApp()
	a.settings = loadSettings()
	a.platformRegistrations = []pluginapi.Registration{testRegistration("owner", func(s pluginapi.Startup) pluginapi.Adapter {
		s.RegisterWindow(pluginapi.SettingsWindow, pluginapi.Window{Root: func(*ui.Context) {}})
		return testPluginAdapter{}
	})}
	if !a.initPlatformState() {
		t.Fatal("no active plugin was loaded")
	}
	a.activatePlatformView()
	defer a.deactivatePlatformView(false)
	view := ui.NewTester(a.settingsView, 560, 720)
	if !view.HasText("开机启动") {
		t.Fatal("settings window does not show 开机启动")
	}
	if err := view.Click("开机启动开关"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.LaunchAtLogin {
		t.Fatal("clicking 开机启动 in settings did not enable it")
	}
	if !shortcutEnabled {
		t.Fatal("enabling the settings switch did not register the login shortcut")
	}
	if !view.HasText("启动后播放音乐") {
		t.Fatal("settings window does not show 启动后播放音乐")
	}
	if err := view.Click("启动后播放音乐开关"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.AutoPlayOnStart {
		t.Fatal("clicking 启动后播放音乐 in settings did not enable it")
	}
	saved := loadSettings()
	if !saved.LaunchAtLogin || !saved.AutoPlayOnStart {
		t.Fatalf("settings window changes were not saved: %+v", saved)
	}
	if dir := os.Getenv("NM_FRAMES"); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
		f, err := os.Create(filepath.Join(dir, "settings-startup.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, view.Image()); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
}

func stubLoginShortcut(t *testing.T, update func(bool) error) {
	t.Helper()
	previous := updateLoginShortcut
	updateLoginShortcut = update
	t.Cleanup(func() { updateLoginShortcut = previous })
}

// A rejected startup shortcut must leave the switch and saved setting off.
func TestLoginShortcutFailureKeepsSettingOff(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	stubLoginShortcut(t, func(bool) error { return errors.New("startup folder not writable") })
	app := newTestApp()
	view := ui.NewTester(app.hostSettingsSection, 560, 320)
	if err := view.Click("开机启动开关"); err != nil {
		t.Fatal(err)
	}
	if app.settings.LaunchAtLogin || loadSettings().LaunchAtLogin || app.toast == "" {
		t.Fatal("failed shortcut was treated as enabled or silently ignored")
	}
}

// The built-in settings page's startup switches take effect in the host at once.
func TestBuiltinSettingsStartupSwitchesUpdateHost(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	shortcut := filepath.Join(t.TempDir(), "音乐.lnk")
	stubLoginShortcut(t, func(enabled bool) error {
		return setWindowsLoginShortcut(enabled, func() (string, error) { return shortcut, nil })
	})
	a := newTestApp()
	a.settings = loadSettings(builtin.Platforms()...)
	a.platformRegistrations = builtin.Platforms()
	if !a.initPlatformState() {
		t.Fatal("no active plugin was loaded")
	}
	a.activatePlatformView()
	defer a.deactivatePlatformView(false)
	adapter, ok := a.platforms[a.platformID].(*fnmusic.Adapter)
	if !ok {
		t.Fatalf("expected the built-in Feiniu adapter, got %T", a.platforms[a.platformID])
	}
	adapter.Home().OpenSettings()
	view := ui.NewTester(a.view, 1050, 700)
	if err := view.Click("开机启动开关"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.LaunchAtLogin {
		t.Fatal("clicking 开机启动 did not update the host settings")
	}
	if err := view.Click("启动后播放音乐开关"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.AutoPlayOnStart {
		t.Fatal("clicking 启动后播放音乐 did not update the host settings")
	}
	launch, autoplay, _, _, _, _ := (platformHost{a: a}).AppPreferences()
	if !launch || !autoplay {
		t.Fatalf("the settings page reads back stale values: launch=%v autoplay=%v", launch, autoplay)
	}
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(shortcut); err != nil {
			t.Fatalf("the login shortcut was not written to the test path: %v", err)
		}
	}
	saved := loadSettings(builtin.Platforms()...)
	if !saved.LaunchAtLogin || !saved.AutoPlayOnStart {
		t.Fatalf("settings were not saved: %+v", saved)
	}
}

// With NM_FRAMES set, saves the real Feiniu settings window with the host's section above it.
func TestSettingsWindowFrameWithBuiltinPlugin(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("NM_FRAMES is not set")
	}
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	defer mygo.App.SetPath(mygo.PathUserData, "")
	a := newTestApp()
	a.settings = loadSettings(builtin.Platforms()...)
	a.platformRegistrations = builtin.Platforms()
	if !a.initPlatformState() {
		t.Fatal("no active plugin was loaded")
	}
	a.activatePlatformView()
	defer a.deactivatePlatformView(false)
	view := ui.NewTester(a.settingsView, 560, 720)
	if !view.HasText("开机启动") || !view.HasText("飞牛音乐") {
		t.Fatal("settings window lacks the host section or the plugin's settings")
	}
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.Create(filepath.Join(dir, "settings-builtin.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, view.Image()); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
}

// The Windows login shortcut points at the running executable and can be removed.
func TestWindowsLoginShortcutLifecycle(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows login shortcut is only available on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "音乐.lnk")
	install := func() (string, error) { return path, nil }
	if err := setWindowsLoginShortcut(true, install); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("login shortcut was empty")
	}
	if err := setWindowsLoginShortcut(false, func() (string, error) { return path, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("login shortcut was not removed: %v", err)
	}
}
