package fnmusic

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// Render the settings layout at narrow and wide window sizes for visual review.
func TestLayoutPreview(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("NM_FRAMES is not set")
	}
	for _, sample := range []struct {
		mode  string
		width float32
	}{{"collapse", 880}, {"hidden", 1440}} {
		host := plugintest.NewHost(ID)
		host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "测试歌曲", Duration: 120000}})
		state := NewState()
		home := NewHome(state, host, NewRuntime(state, &platformPreferences{SidebarMode: sample.mode}))
		home.OpenSettings()
		view := ui.NewTester(home.mainWindow, int(sample.width), 760)
		file, err := os.Create(filepath.Join(dir, "fnmusic-"+sample.mode+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, view.Image()); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
