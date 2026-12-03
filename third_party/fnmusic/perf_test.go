package fnmusic

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// An idle settings page settles instead of asking for frames forever.
func TestSettingsIdleFrames(t *testing.T) {
	state := NewState()
	home := NewHome(state, plugintest.NewHost(ID), NewRuntime(state, &platformPreferences{}))
	home.OpenSettings()
	view := ui.NewTester(home.mainWindow, 1050, 700)
	for i := 0; i < 8 && view.FramePending(); i++ {
		view.Frame()
	}
	if view.FramePending() {
		t.Fatal("the settings page kept asking for frames while idle")
	}
}
