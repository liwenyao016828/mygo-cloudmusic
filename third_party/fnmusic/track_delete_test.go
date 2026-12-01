package fnmusic

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// The first confirmation only asks again: nothing is deleted until the
// second one, and cancelling either keeps the song.
func TestDeleteTracksNeedsTwoConfirmations(t *testing.T) {
	host := plugintest.NewHost(ID)
	home := NewHome(NewState(), host)
	home.deleteTrackRefs = []string{"ref-1"}
	home.deleteTrackName, home.deleteTrackPath = "一", "/music/一.flac"
	home.deleteTrackOpen = true

	home.askDeleteTracks()
	if home.deleteTrackOpen || !home.deleteTrackConfirmOpen || len(home.deleteTrackRefs) != 1 {
		t.Fatalf("after the first confirmation: open=%v confirm=%v refs=%v",
			home.deleteTrackOpen, home.deleteTrackConfirmOpen, home.deleteTrackRefs)
	}
	home.cancelDeleteTracks()
	if home.deleteTrackConfirmOpen || len(home.deleteTrackRefs) != 0 {
		t.Fatalf("cancelling kept %v", home.deleteTrackRefs)
	}
	if refs := home.deleteTrackRefs; len(refs) != 0 {
		t.Fatalf("deleted after cancelling: %v", refs)
	}
}

// A playlist song has no file path until the server resolves it, so the
// first confirmation cannot delete blind.
func TestDeleteTracksWithoutPathCannotContinue(t *testing.T) {
	for _, scenario := range []struct {
		name    string
		path    string
		loading bool
		failure string
	}{
		{name: "missing"},
		{name: "loading", path: "/music/一.flac", loading: true},
		{name: "partial failure", path: "/music/一.flac", failure: "读取另一个文件失败"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			home := NewHome(NewState(), plugintest.NewHost(ID))
			home.deleteTrackRefs, home.deleteTrackName = []string{"ref-1"}, "一"
			home.deleteTrackOpen = true
			home.deleteTrackPath = scenario.path
			home.deleteTrackPathLoading, home.deleteTrackPathError = scenario.loading, scenario.failure
			view := ui.NewTester(func(c *ui.Context) { home.dialogs(c) }, 520, 420)
			if err := view.Click("继续删除"); err != nil {
				t.Fatal(err)
			}
			if home.deleteTrackConfirmOpen {
				t.Fatal("advanced without resolving every file path")
			}
			home.askDeleteTracks()
			if home.deleteTrackConfirmOpen {
				t.Fatal("advanced through the action without resolving every file path")
			}
		})
	}
}

// The first dialog only asks again; the file is deleted after the second
// click, not before.
func TestDeleteTrackDialogDeletesAfterSecondClick(t *testing.T) {
	host := plugintest.NewHost(ID)
	home := NewHome(NewState(), host)
	home.deleteTrackOpen = true
	home.deleteTrackName, home.deleteTrackArtists = "一", "歌手"
	home.deleteTrackPath, home.deleteTrackRefs = "/music/一.flac", []string{"ref-1"}

	done := make(chan struct{}, 1)
	old := deleteTrackFiles
	deleteTrackFiles = func(*backend.Client, []string) error {
		done <- struct{}{}
		return nil
	}
	defer func() { deleteTrackFiles = old }()

	view := ui.NewTester(func(c *ui.Context) { home.dialogs(c) }, 520, 420)
	if err := view.Click("继续删除"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		t.Fatal("deleted after the first confirmation")
	default:
	}
	if err := view.Click("永久删除文件"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the second confirmation did not delete")
	}
}
