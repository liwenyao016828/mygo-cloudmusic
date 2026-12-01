package fnmusic

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

// Settings switches between a narrow rail and hidden navigation and persists each selection.
func TestSidebarModeChangesFromSettings(t *testing.T) {
	state := NewState()
	prefs := &platformPreferences{}
	runtime := NewRuntime(state, prefs)
	home := NewHome(state, plugintest.NewHost(ID), runtime)
	home.ResetNavigation(Route{Page: PageSettings})
	view := ui.NewTester(home.mainWindow, 1050, 700)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("折叠")
	if home.sideWidth() <= 0 || home.sideWidth() >= sidebarWidth || runtime.SidebarMode() != "collapse" {
		t.Fatalf("collapse kept width %v and saved mode %q", home.sideWidth(), runtime.SidebarMode())
	}
	click("展开侧边栏")
	if home.sideWidth() != sidebarWidth || runtime.SidebarMode() != "" {
		t.Fatalf("expand kept width %v and saved mode %q", home.sideWidth(), runtime.SidebarMode())
	}
	click("隐藏")
	if home.sideWidth() != 0 || runtime.SidebarMode() != "hidden" {
		t.Fatalf("hide kept width %v and saved mode %q", home.sideWidth(), runtime.SidebarMode())
	}
}

// Settings under the hidden navigation must frost the header behind its icons.
func TestSettingsHeaderCoversScrollingContent(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{SidebarMode: "hidden"}))
	home.ResetNavigation(Route{Page: PageSettings})
	view := ui.NewTester(home.mainWindow, 1050, 700)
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
