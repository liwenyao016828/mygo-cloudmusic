package fnmusic

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/fnmusic/uikit"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// Hidden navigation must still open settings from the library with no back history.
func TestHiddenSidebarOpensSettings(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{SidebarMode: "hidden"}))
	view := ui.NewTester(home.mainWindow, 1050, 700)
	if err := view.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if home.Route().Page != PageSettings {
		t.Fatalf("settings click opened %v", home.Route())
	}
}

// Opening the full settings sidebar from the folded rail used to squeeze the dock from both sides.
func TestDockStaysCenteredInContentAfterOpeningSettings(t *testing.T) {
	const width = 880
	state := NewState()
	host := plugintest.NewHost(ID)
	host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "测试歌曲", Duration: 120000}})
	home := NewHome(state, host, NewRuntime(state, &platformPreferences{SidebarMode: "collapse"}))
	view := ui.NewTester(home.mainWindow, width, 580)
	if err := view.Click("设置"); err != nil {
		t.Fatal(err)
	}
	progress, ok := view.Find("播放进度")
	want := (width + uikit.RailWidth(width) + uikit.SidebarWidth(width)) / 2
	if center := progress.X + progress.W/2; !ok || center < want-1 || center > want+1 {
		t.Fatalf("progress is centered at %v, want %v", center, want)
	}
}

// Folding the music rail used to fold the settings categories too; switching modes must preserve their own layout and selection.
func TestSidebarModeChangesFromSettings(t *testing.T) {
	state := NewState()
	prefs := &platformPreferences{}
	runtime := NewRuntime(state, prefs)
	home := NewHome(state, plugintest.NewHost(ID), runtime)
	home.ResetNavigation(Route{Page: PageSettings})
	view := ui.NewTester(home.mainWindow, 1050, 700)
	if err := view.Click("外观"); err != nil {
		t.Fatal(err)
	}
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	for _, choice := range []struct {
		label, mode  string
		libraryWidth float32
	}{
		{"折叠", "collapse", uikit.RailWidth(1050)},
		{"隐藏", "hidden", 0},
		{"展开", "", uikit.SidebarWidth(1050)},
	} {
		click(choice.label)
		settingsWidth := uikit.RailWidth(1050) + uikit.SidebarWidth(1050)
		if home.sideWidth() != settingsWidth || runtime.SidebarMode() != choice.mode {
			t.Fatalf("%s kept width %v and saved mode %q", choice.label, home.sideWidth(), runtime.SidebarMode())
		}
		click("音频")
		if home.settingsCategory != "音频" {
			t.Fatalf("%s left the audio category inaccessible", choice.label)
		}
		category, ok := view.AccessByRole(ui.RoleButton, "飞牛音乐")
		if !ok {
			t.Fatalf("%s lost the Feiniu category button", choice.label)
		}
		bounds := category.Bounds
		view.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		if home.settingsCategory != "飞牛音乐" {
			t.Fatalf("%s let the account button intercept the Feiniu category", choice.label)
		}
		click("外观")
		click("音乐库")
		if home.Route().Page != PageLibrary || home.sideWidth() != choice.libraryWidth {
			t.Fatalf("leaving settings mode %q kept the wrong primary width: route %v, width %v", choice.mode, home.Route(), home.sideWidth())
		}
		if choice.mode != "hidden" {
			click("设置")
		} else {
			click("设置")
		}
		if home.Route().Page != PageSettings || home.settingsCategory != "外观" || home.sideWidth() != settingsWidth {
			t.Fatalf("reopening settings mode %q did not expand the secondary menu", choice.mode)
		}
	}
}

// The header search entry and shortcut focus the same input in every sidebar mode.
func TestSearchOpensFromNavigation(t *testing.T) {
	for _, mode := range []string{"", "collapse", "hidden"} {
		state := NewState()
		home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{SidebarMode: mode}))
		view := ui.NewTester(home.mainWindow, 880, 580)
		if err := view.Click("打开搜索"); err != nil {
			t.Fatal(err)
		}
		if !view.Focused("搜索") {
			t.Fatalf("mode %q did not focus the search field", mode)
		}
		view.Key(0, ui.KeyEscape)
		view.Key(ui.Cmd, ui.KeyF)
		view.Type("音乐")
		view.Key(0, ui.KeyEnter)
		if route := home.Route(); route.Page != PageSearch || route.Query != "音乐" || home.searchPopupOpen {
			t.Fatalf("mode %q submitted to %v, popup open: %v", mode, route, home.searchPopupOpen)
		}
	}
}

// The account dropdown still opens the connection form after moving it out of the music rail.
func TestNavigationAccountOpensConnection(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID))
	view := ui.NewTester(home.mainWindow, 880, 580)
	if err := view.Click("账户：飞牛音乐"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("连接飞牛音乐…"); err != nil {
		t.Fatal(err)
	}
	if home.Route().Page != PageSettings || !home.connectionOpen || home.accountOpen {
		t.Fatal("the account action did not open the connection form")
	}
}

// On the library page, settings must not be reachable from both the icon rail and the text sidebar.
func TestLibraryHasOneSettingsAction(t *testing.T) {
	for _, mode := range []string{"", "collapse", "hidden"} {
		state := NewState()
		home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{SidebarMode: mode}))
		view := ui.NewTester(home.mainWindow, 1050, 700)
		var actions []ui.AccessInfo
		for _, info := range view.AccessAll() {
			if info.Role == ui.RoleButton && info.Name == "设置" && !info.Offscreen {
				actions = append(actions, info)
			}
		}
		if len(actions) != 1 {
			t.Fatalf("mode %q exposed %d settings actions", mode, len(actions))
		}
		bounds := actions[0].Bounds
		view.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		if home.Route().Page != PageSettings {
			t.Fatalf("mode %q could not open settings", mode)
		}
	}
}

// The rail footer reaches the window bottom instead of reserving the content dock's height.
func TestRailFooterReachesWindowBottom(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID))
	view := ui.NewTester(home.mainWindow, 1050, 700)
	bounds, ok := view.Find("设置")
	if !ok {
		t.Fatal("the rail has no settings entry")
	}
	if bounds.Y+bounds.H < 680 {
		t.Fatalf("settings footer ends at %v, too far above the window bottom", bounds.Y+bounds.H)
	}
}

// Hidden settings move category navigation into the content instead of reopening the sidebar.
func TestHiddenSettingsMovesCategoriesIntoContent(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{SidebarMode: "hidden"}))
	home.ResetNavigation(Route{Page: PageSettings})
	view := ui.NewTester(home.mainWindow, 1050, 700)
	if !view.HasText("外观") {
		t.Fatal("hidden settings did not render inline categories")
	}
	if err := view.Click("外观"); err != nil {
		t.Fatal(err)
	}
	if home.settingsCategory != "外观" {
		t.Fatalf("inline category click selected %q", home.settingsCategory)
	}
}

// Settings under the hidden navigation must frost the header behind its content navigation.
func TestSettingsHeaderCoversScrollingContent(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{SidebarMode: "hidden"}))
	home.ResetNavigation(Route{Page: PageSettings})
	view := ui.NewTester(home.mainWindow, 1050, 700)
	if err := view.Click("外观"); err != nil {
		t.Fatal(err)
	}
	if !home.underTop {
		t.Fatal("settings page left the header edge transparent")
	}
	if !view.HasText("侧边栏显示") {
		t.Fatal("settings page did not render")
	}
}

// The dock's top line seeks to the dragged position only on release.
func TestDockProgressSeeksOnRelease(t *testing.T) {
	host := plugintest.NewHost(ID)
	host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "测试歌曲", Duration: 120000}})
	home := NewHome(NewState(), host)
	view := ui.NewTester(home.playerBar, 1050, 700)
	dockProgress, ok := view.Find("播放进度")
	if !ok || dockProgress.Y >= 650 {
		t.Fatalf("expected progress at the top of the dock, got %v", dockProgress)
	}
	y := dockProgress.Y + dockProgress.H/2
	view.Press(dockProgress.X+dockProgress.W/4, y)
	view.Move(dockProgress.X+dockProgress.W/2, y)
	if host.Engine.Position() != 0 {
		t.Fatal("seek ran before release")
	}
	view.Release(dockProgress.X+dockProgress.W/2, y)
	if got := host.Engine.Position(); got < 59*time.Second || got > 61*time.Second {
		t.Fatalf("released at the midpoint, seek went to %v", got)
	}
}

// A saved shuffle and repeat combination must rejoin the exclusive dock modes.
func TestDockPlaybackModeClearsLegacyCombination(t *testing.T) {
	host := plugintest.NewHost(ID)
	host.Engine.ToggleShuffle()
	host.Engine.CycleRepeat()
	home := NewHome(NewState(), host)
	view := ui.NewTester(home.playerBar, 1050, 700)
	if err := view.Click("随机播放"); err != nil {
		t.Fatal(err)
	}
	if host.Engine.Shuffle() || host.Engine.Repeat() != pluginapi.RepeatOff {
		t.Fatalf("expected sequential playback, got shuffle=%v repeat=%v", host.Engine.Shuffle(), host.Engine.Repeat())
	}
}
