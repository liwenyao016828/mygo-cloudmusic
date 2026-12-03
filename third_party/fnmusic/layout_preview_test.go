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

type layoutPreviewHost struct {
	*plugintest.Host
}

func (*layoutPreviewHost) AppPreferences() (bool, bool, int, string, string, string) {
	return true, true, 5, "fixed", "lyrics", "queue"
}

func (*layoutPreviewHost) SetAppPreferences(bool, bool, int, string, string, string) {}

func (*layoutPreviewHost) RememberNowPlayingPane(string) {}

// Render the music and settings navigation at narrow and wide window sizes for visual review.
func TestLayoutPreview(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("NM_FRAMES is not set")
	}
	for _, sample := range []struct {
		mode  string
		width float32
	}{{"", 1180}, {"collapse", 880}, {"hidden", 1440}} {
		host := &layoutPreviewHost{Host: plugintest.NewHost(ID)}
		host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "测试歌曲", Duration: 120000}})
		state := NewState()
		home := NewHome(state, host, NewRuntime(state, &platformPreferences{SidebarMode: sample.mode}))
		name := sample.mode
		if name == "" {
			name = "expanded"
		}
		for _, page := range []Route{{Page: PageLibrary}, {Page: PageSettings}} {
			home.ResetNavigation(page)
			view := ui.NewTester(home.mainWindow, int(sample.width), 760)
			filename := "fnmusic-" + name + ".png"
			if page.Page == PageLibrary {
				filename = "fnmusic-" + name + "-library.png"
			}
			file, err := os.Create(filepath.Join(dir, filename))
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
}
