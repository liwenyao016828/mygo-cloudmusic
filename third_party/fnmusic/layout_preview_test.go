package fnmusic

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/lyrics"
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

// Render the discovery page with catalog data so its horizontal shelf and
// chart order can be reviewed without a live gateway.
func TestDiscoveryPreview(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("NM_FRAMES is not set")
	}
	host := plugintest.NewHost(ID)
	state := NewState()
	client, err := backend.New(backend.Config{Address: "http://127.0.0.1:1", Username: "小音波BT"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Logout()
	if err := state.Attach(client); err != nil {
		t.Fatal(err)
	}
	playlists := []pluginapi.Playlist{
		{ID: 1, Name: "民谣 | 听一首民谣，诉半两温柔", Ref: "online:playlist:public:a:b:playlist:民谣", PlayCount: 24000, TrackCount: 100},
		{ID: 2, Name: "机车BGM ◆ 节奏激昂", Ref: "online:playlist:public:b:b:playlist:机车", PlayCount: 17000, TrackCount: 500},
		{ID: 3, Name: "祇要食得夠快，脂肪就追我唔到", Ref: "online:playlist:public:c:b:playlist:减脂", PlayCount: 9533, TrackCount: 657},
		{ID: 4, Name: "『日系』点亮心灵，奏响天籁之音", Ref: "online:playlist:public:d:b:playlist:日系", PlayCount: 7061},
		{ID: 5, Name: "热歌榜", Ref: "online:playlist:public:e:b:chart:热歌"},
		{ID: 6, Name: "新歌榜", Ref: "online:playlist:public:f:b:chart:新歌"},
		{ID: 7, Name: "每日推荐", Ref: "online:playlist:daily:1"},
	}
	state.SetPlaylists(playlists)
	catalog := state.Catalog()
	for _, pl := range playlists {
		pager := catalog.discoveryPreview(pl.Ref)
		pager.Land(0, []pluginapi.Track{
			{ID: pl.ID*10 + 1, Name: "哪里都是你", Artists: []pluginapi.Artist{{Name: "队长"}}},
			{ID: pl.ID*10 + 2, Name: "发如雪", Artists: []pluginapi.Artist{{Name: "周杰伦"}}},
			{ID: pl.ID*10 + 3, Name: "我不难过", Artists: []pluginapi.Artist{{Name: "孙燕姿"}}},
		}, discoveryPreviewSize)
	}
	home := NewHome(state, host, NewRuntime(state, &platformPreferences{Config: connectionConfig{Username: "小音波BT"}}))
	home.route = Route{Page: PageLibrary}
	view := ui.NewTester(home.mainWindow, 1600, 980)
	view.Frame()
	file, err := os.Create(filepath.Join(dir, "fnmusic-discovery.png"))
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

type roamSampleArtwork struct {
	cover *ui.Bitmap
	tint  ui.Color
}

func (art roamSampleArtwork) Bitmap() *ui.Bitmap { return art.cover }
func (roamSampleArtwork) Blurred() *ui.Bitmap    { return nil }
func (art roamSampleArtwork) Tint() ui.Color     { return art.tint }
func (roamSampleArtwork) Failed() bool           { return false }

type roamSampleHost struct {
	*plugintest.Host
	art map[string]roamSampleArtwork
}

func (host roamSampleHost) Artwork(ref string, _ int) (*ui.Bitmap, bool) {
	art, ok := host.art[ref]
	return art.cover, ok
}

func (host roamSampleHost) DecodedArtwork(ref string, _ int, _ bool) pluginapi.DecodedArtwork {
	if art, ok := host.art[ref]; ok {
		return art
	}
	return nil
}

// Render the recommendation player before and after a song change for visual review.
func TestRecommendationPreview(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("NM_FRAMES is not set")
	}
	host := roamSampleHost{Host: plugintest.NewHost(ID), art: make(map[string]roamSampleArtwork)}
	logo, err := os.ReadFile(filepath.Join("..", "..", "resources", "icon.png"))
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		ref  string
		fill color.RGBA
		tint ui.Color
	}{{"jade", color.RGBA{27, 119, 105, 255}, ui.Hex("#1b7769")}, {"rose", color.RGBA{236, 165, 181, 255}, ui.Hex("#eca5b5")}} {
		cover := image.NewRGBA(image.Rect(0, 0, 480, 480))
		draw.Draw(cover, cover.Bounds(), image.NewUniform(sample.fill), image.Point{}, draw.Src)
		draw.Draw(cover, image.Rect(60, 60, 420, 420), image.NewUniform(color.RGBA{233, 225, 214, 255}), image.Point{}, draw.Src)
		draw.Draw(cover, image.Rect(70, 70, 410, 410), image.NewUniform(sample.fill), image.Point{}, draw.Src)
		host.art[sample.ref] = roamSampleArtwork{ui.NewBitmap(cover), sample.tint}
	}
	state := NewState()
	client, err := backend.New(backend.Config{Address: "http://127.0.0.1:1", Username: "试听账号"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Logout()
	if err := state.Attach(client); err != nil {
		t.Fatal(err)
	}
	tracks := []pluginapi.Track{
		{ID: 1, Name: "深夜漫游", Duration: 180000, Artists: []pluginapi.Artist{{Name: "试听歌手"}}},
		{ID: 2, Name: "日落之后", Duration: 180000, Artists: []pluginapi.Artist{{Name: "试听歌手"}}},
	}
	tracks[0].Album.PicURL, tracks[1].Album.PicURL = "jade", "rose"
	host.Engine.PlayRadio("fnmusic-roam", tracks, nil)
	host.Engine.SetLyrics([]lyrics.Line{
		{At: 0, Text: "晚风从耳边经过"},
		{At: 4 * time.Second, Text: "月色落在无人的街"},
		{At: 8 * time.Second, Text: "漫过城市的灯火"},
		{At: 12 * time.Second, Text: "还有一首歌没听完"},
		{At: 16 * time.Second, Text: "就让今夜慢一点"},
	})
	host.Engine.Seek(9 * time.Second)
	home := NewHome(state, host, NewRuntime(state, &platformPreferences{Config: connectionConfig{Username: "试听账号"}}))
	home.accountLogo, err = ui.DecodeBitmap(logo)
	if err != nil {
		t.Fatal(err)
	}
	view := ui.NewTester(home.mainWindow, 1440, 900)
	save := func(t *testing.T, tester *ui.Tester, name string) {
		t.Helper()
		tester.Advance(time.Second)
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, tester.Image()); err != nil {
			t.Fatal(err)
		}
	}
	save(t, view, "fnmusic-recommendation.png")
	if err := view.Click("下一首"); err != nil {
		t.Fatal(err)
	}
	narrow := ui.NewTester(home.mainWindow, 900, 650)
	if err := narrow.Click("试听账号"); err != nil {
		t.Fatal(err)
	}
	save(t, narrow, "fnmusic-recommendation-narrow.png")
}
