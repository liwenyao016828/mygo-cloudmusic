package fnmusic

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/fnmusic/uikit"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// Opening recommendation leaves the playing queue and position intact until the listener starts roaming.
func TestRecommendationNavigationKeepsPlayback(t *testing.T) {
	host := plugintest.NewHost(ID)
	state := NewState()
	client, err := backend.New(backend.Config{Address: "http://127.0.0.1:1", Username: "试听账号"})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Attach(client); err != nil {
		t.Fatal(err)
	}
	home := NewHome(state, host)
	scope, cancel := context.WithCancel(context.Background())
	cancel()
	home.scope = scope
	home.ResetNavigation(Route{Page: PageLibrary})
	tracks := []pluginapi.Track{{ID: 1, Name: "当前歌曲", Duration: 180000}, {ID: 2, Name: "队列中的下一首"}}
	host.Engine.PlayQueue(tracks, 0)
	host.Engine.Seek(24 * time.Second)
	view := ui.NewTester(home.mainWindow, 1000, 700)
	if err := view.Click("推荐"); err != nil {
		t.Fatal(err)
	}
	if home.Route().Page != PageRoam || home.roamStarting || host.Engine.Radio() != "" {
		t.Fatal("entering recommendation requested roaming")
	}
	if current, queue := host.Engine.Current(), host.Engine.Queue(); current == nil || current.ID != 1 || len(queue) != 2 || queue[1].ID != 2 || !host.Engine.Playing() || host.Engine.Position() != 24*time.Second {
		t.Fatal("entering recommendation changed the active playback")
	}
	if err := view.Click("开始漫游"); err != nil {
		t.Fatal(err)
	}
	if !home.roamStarting {
		t.Fatal("explicitly starting roaming did not request it")
	}
}

// The shelf arrows keep scrolling in either direction when they reach the first or last item.
func TestTreasureShelfArrows(t *testing.T) {
	home := NewHome(NewState(), plugintest.NewHost(ID))
	playlists := make([]pluginapi.Playlist, 12)
	for index := range playlists {
		playlists[index] = pluginapi.Playlist{ID: int64(index + 1), Name: fmt.Sprintf("歌单 %d", index+1)}
	}
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(36).Children(func() { home.treasureShelf(c, playlists) })
	}, 850, 360)
	strip := &home.treasureScroll
	const stride = 162 + discoveryStripGap
	click := func(label string, want int) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
		view.Advance(time.Second)
		view.Frame()
		if got := int((strip.scroll.X+0.5)/stride) % len(playlists); got != want {
			t.Fatalf("%s: first item = %d, want %d (offset %v)", label, got, want, strip.scroll.X)
		}
	}
	click("向左滚动歌单", len(playlists)-1)
	click("向左滚动歌单", len(playlists)-2)
	click("向右滚动歌单", len(playlists)-1)
	click("向右滚动歌单", 0)
	click("向右滚动歌单", 1)
	click("向左滚动歌单", 0)
	view.Move(400, 140)
	view.Wheel(400, 140, -stride, 0)
	view.Advance(100 * time.Millisecond)
	view.Advance(time.Second)
	if got := int((strip.scroll.X+0.5)/stride) % len(playlists); got != len(playlists)-1 {
		t.Fatalf("horizontal wheel did not scroll through the seam: first item = %d, offset %v", got, strip.scroll.X)
	}
}

// Scrolling the featured charts left from the first chart exposes the last chart and its play button.
func TestFeaturedChartsWrapToPlayableLastChart(t *testing.T) {
	host := plugintest.NewHost(ID)
	home := NewHome(NewState(), host)
	charts := []pluginapi.Playlist{{ID: 1, Name: "热歌榜", Ref: "first"}, {ID: 2, Name: "新歌榜", Ref: "middle"}, {ID: 3, Name: "末尾榜单", Ref: "last"}}
	pages := paging.New[pluginapi.Track](PageSize, 0, nil, nil)
	pages.Land(0, []pluginapi.Track{{ID: 27, Name: "末尾榜单的歌曲"}}, 1)
	home.state.Catalog().Lists[3] = &List{ID: 3, Spec: Spec{Kind: ListPlaylist}, Pages: pages}
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(36).Children(func() { home.featuredCharts(c, charts) })
	}, 640, 350)
	if err := view.Click("向左滚动榜单"); err != nil {
		t.Fatal(err)
	}
	view.Advance(time.Second)
	view.Frame()
	if err := view.Click("播放末尾榜单"); err != nil {
		t.Fatal(err)
	}
	if current := host.Engine.Current(); current == nil || current.ID != 27 || !host.Engine.Playing() {
		t.Fatalf("wrapped chart did not start playing: %v", current)
	}
}

// A banner clicked before tracks load must start playback when its page arrives.
func TestDiscoveryBannerPlaysAfterLoad(t *testing.T) {
	host := plugintest.NewHost(ID)
	home := NewHome(NewState(), host)
	playlist := pluginapi.Playlist{ID: 42, Name: "测试歌单"}
	pages := paging.New[pluginapi.Track](PageSize, 0, nil, nil)
	home.state.Catalog().Lists[playlist.ID] = &List{ID: playlist.ID, Spec: Spec{Kind: ListPlaylist}, Pages: pages}
	view := ui.NewTester(func(c *ui.Context) { home.discoverBanners(c, []discoveryBanner{{playlist: playlist}}) }, 850, 300)
	if err := view.Click("播放歌单：测试歌单"); err != nil {
		t.Fatal(err)
	}
	pages.Land(0, []pluginapi.Track{{ID: 123, Name: "测试歌曲"}}, 1)
	if current := host.Engine.Current(); current == nil || current.ID != 123 || !host.Engine.Playing() {
		t.Fatalf("loaded playlist did not start playing: %v", current)
	}
}

// Reopening discovery picks a different chart while ordinary rebuilds keep the current banner and its playback target.
func TestHotBannerRotatesOnReentry(t *testing.T) {
	host := plugintest.NewHost(ID)
	home := NewHome(NewState(), host)
	charts := []pluginapi.Playlist{
		{ID: 31, Name: "热歌榜", Ref: "online:playlist:public:e:b:chart:热歌"},
		{ID: 32, Name: "新歌榜", Ref: "online:playlist:public:f:b:chart:新歌"},
	}
	for _, chart := range charts {
		pages := paging.New[pluginapi.Track](PageSize, 0, nil, nil)
		pages.Land(0, []pluginapi.Track{{ID: chart.ID + 100, Name: chart.Name}}, 1)
		home.state.Catalog().Lists[chart.ID] = &List{ID: chart.ID, Spec: Spec{Kind: ListPlaylist}, Pages: pages}
	}
	home.ResetNavigation(Route{Page: PageLibrary})
	view := ui.NewTester(func(c *ui.Context) { home.discoverBanners(c, home.discoveryBanners(nil, charts)) }, 850, 300)
	first := home.discoveryHot.id
	view.Frame()
	if home.discoveryHot.id != first {
		t.Fatal("redrawing changed the selected chart")
	}
	home.Open(Route{Page: PageRoam})
	home.Back()
	view.Frame()
	if home.discoveryHot.id == first {
		t.Fatal("returning to discovery selected the same chart")
	}
	for _, chart := range charts {
		if chart.ID != home.discoveryHot.id {
			continue
		}
		if err := view.Click("播放歌单：" + chart.Name); err != nil {
			t.Fatal(err)
		}
		if current := host.Engine.Current(); current == nil || current.ID != chart.ID+100 {
			t.Fatalf("hot banner did not play its selected chart: %v", current)
		}
		return
	}
	t.Fatal("hot banner selected a chart outside the available catalog")
}

// Both chart layouts play from the chosen row or from the first song for a whole-chart click.
func TestDiscoveryChartPlayback(t *testing.T) {
	host := plugintest.NewHost(ID)
	home := NewHome(NewState(), host)
	chart := pluginapi.Playlist{ID: 42, Name: "热歌榜", Ref: "online:playlist:public:e:b:chart:热歌"}
	tracks := []pluginapi.Track{{ID: 123, Name: "第一首"}, {ID: 124, Name: "第二首"}}
	catalog := home.state.Catalog()
	catalog.discoveryPreview(chart.Ref).Land(0, tracks, len(tracks))
	pages := paging.New[pluginapi.Track](PageSize, 0, nil, nil)
	pages.Land(0, tracks, len(tracks))
	catalog.Lists[chart.ID] = &List{ID: chart.ID, Spec: Spec{Kind: ListPlaylist}, Pages: pages}
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			home.chartPreviewCard(c.Key("featured"), chart)
			home.chartSongList(c.Key("songs"), []pluginapi.Playlist{chart})
		})
	}, 850, 400)
	for _, click := range []struct {
		label string
		want  int64
	}{{"第二首", 124}, {"播放热歌榜", 123}, {"播放：第二首", 124}, {"播放榜单：热歌榜", 123}} {
		if err := view.Click(click.label); err != nil {
			t.Fatal(err)
		}
		if current := host.Engine.Current(); current == nil || current.ID != click.want || !host.Engine.Playing() {
			t.Fatalf("%q did not start track %d: %v", click.label, click.want, current)
		}
	}
}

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
	if err := view.Click("飞牛音乐"); err != nil {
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
