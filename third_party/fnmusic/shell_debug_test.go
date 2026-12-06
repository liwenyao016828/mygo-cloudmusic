package fnmusic

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// The header's settings action is clickable outside the dock and sidebar.
func TestHeaderSettingsOnRight(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{}))
	view := ui.NewTester(home.mainWindow, 1180, 780)
	bounds, ok := view.Find("设置")
	if !ok {
		t.Fatal("the rail has no settings entry")
	}
	if bounds.Y > 46 || bounds.X < 1000 {
		t.Fatalf("settings sits at %v, not in the upper-right header", bounds)
	}
	if err := view.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if home.Route().Page != PageSettings {
		t.Fatalf("the rail's settings entry opened %v", home.Route())
	}
}
