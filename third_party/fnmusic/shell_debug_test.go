package fnmusic

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// The rail's settings entry opens the settings, clear of the dock: the dock
// used to span the whole window and swallow the click.
func TestRailShowsSettingsAtTheFoot(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{}))
	view := ui.NewTester(home.mainWindow, 1180, 780)
	bounds, ok := view.Find("设置")
	if !ok {
		t.Fatal("the rail has no settings entry")
	}
	if bounds.Y < 600 {
		t.Fatalf("settings sits at %v, not at the window's foot", bounds.Y)
	}
	if err := view.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if home.Route().Page != PageSettings {
		t.Fatalf("the rail's settings entry opened %v", home.Route())
	}
}
