package fnmusic

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/fnmusic/uikit"
)

func FavoritesRoute() Route {
	return Route{Page: PagePlaylist, ID: backend.FavoritesID}
}

func (h *Home) shellNavigation() shell {
	username, status := h.accountLabel()
	library := uikit.NavItem{
		Icon:     iconNote,
		Label:    "音乐库",
		Selected: h.route.Page == PageLibrary,
		OnClick:  func() { h.navigate(Route{Page: PageLibrary}) },
	}
	music := []uikit.NavItem{library}
	if h.state.Connected() {
		library.Icon, library.Label = iconPlay, "发现"
		music = []uikit.NavItem{{
			Icon: iconRadio, Label: "推荐", Selected: h.route.Page == PageRoam,
			OnClick: func() { h.navigate(Route{Page: PageRoam}) },
		}, library, {
			Icon:     iconHeart,
			Label:    "我喜欢",
			Selected: h.route.Page == PagePlaylist && h.route.ID == backend.FavoritesID,
			OnClick:  func() { h.navigate(FavoritesRoute()) },
		}, uikit.NavItem{
			Icon:     iconClock,
			Label:    "最近播放",
			Selected: h.route.Page == PagePlaylist && h.route.ID == backend.RecentID,
			OnClick:  func() { h.navigate(Route{Page: PagePlaylist, ID: backend.RecentID}) },
		}}
	}
	settings := uikit.NavItem{
		Icon:     iconSettings,
		Label:    "设置",
		Selected: h.route.Page == PageSettings,
		OnClick:  func() { h.navigate(Route{Page: PageSettings}) },
	}
	s := shell{
		Account: func(c *ui.Context) {
			h.accountRow(c, username, status, h.accountActions())
		},
		Search: func(c *ui.Context) {
			h.searchField(c, "搜索歌曲、歌手、播客", func(query string) {
				if query = strings.TrimSpace(query); query != "" {
					h.searchPopupOpen = false
					h.navigate(Route{Page: PageSearch, Query: query, Kind: "songs"})
				}
			})
		},
		Music:    music,
		Settings: settings,
		Sidebar:  []uikit.NavGroup{{Items: music}},
	}
	if h.route.Page == PageSettings {
		category := h.settingsCategory
		if category == "" {
			category = settingsCategories[0]
		}
		items := make([]uikit.NavItem, 0, len(settingsCategories))
		for _, name := range settingsCategories {
			name := name
			items = append(items, uikit.NavItem{
				Icon:     settingsIcon(name),
				Label:    name,
				Selected: category == name,
				OnClick:  func() { h.settingsCategory = name; h.host.Invalidate() },
			})
		}
		s.Sidebar = []uikit.NavGroup{{Title: "设置", Items: items}}
		s.Search = nil
	}
	if h.route.Page == PageSearch || h.route.Page == PageSearchAlbums || h.route.Page == PageSearchArtists {
		s.Sidebar = append(s.Sidebar, uikit.NavGroup{
			Title: "搜索",
			Items: []uikit.NavItem{{
				Icon:     iconSearch,
				Label:    "搜索结果",
				Selected: true,
				OnClick:  func() { h.navigate(h.route) },
			}},
		})
	}
	return s
}

// settingsIcon is the icon of a settings category, as the sidebar shows.
func settingsIcon(category string) *ui.SVG {
	switch category {
	case "飞牛音乐":
		return iconServer
	case "外观":
		return iconAppearance
	case "音频":
		return iconEqualizer
	case "歌词":
		return iconLyrics
	case "缓存":
		return iconCache
	case "关于":
		return iconInfo
	default:
		return iconSettings
	}
}

// accountLabel is the name of the account and what it is doing, as the
// sidebar's account entry shows.
func (h *Home) accountLabel() (string, string) {
	if h == nil || h.state == nil {
		return "飞牛音乐", "未连接"
	}
	cfg := toConnectionConfig(h.state.Config())
	username := cfg.Username
	if username == "" {
		username = "飞牛音乐"
	}
	status := "未连接"
	if h.state.Connected() {
		status = "已连接"
	} else if h.state.Connecting() {
		status = "正在连接…"
	} else if h.state.Error() != nil {
		status = "连接失败"
	}
	return username, status
}

func ArtistSongsRoute(id int64, ref string) Route {
	return Route{Page: PagePlaylist, ID: id, Kind: backend.KindArtist, Query: ref}
}

func (h *Home) CloseTransient() {
	if h == nil {
		return
	}
	h.accountOpen = false
	h.searchPopupOpen = false
	h.closePlaybackView()
	h.connectionGen++
	h.connectionOpen, h.connectionBusy, h.connectionError = false, false, ""
	h.nameOpen, h.deleteOpen = false, false
	h.cancelDeleteTracks()
}

func (h *Home) sidebar(c *ui.Context) {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	cfg := toConnectionConfig(h.state.Config())
	username := cfg.Username
	if username == "" {
		username = "飞牛音乐"
	}
	status := "未连接"
	if h.state.Connected() {
		status = "已连接"
	} else if h.state.Connecting() {
		status = "正在连接…"
	} else if h.state.Error() != nil {
		status = "连接失败"
	}
	ui.Column(c.Key("platform-sidebar-content")).Fill().Children(func() {
		h.accountRow(c, username, status, h.accountActions())
		h.searchField(c, "搜索歌曲、歌手、播客", func(query string) {
			if query = strings.TrimSpace(query); query != "" {
				h.navigate(Route{Page: PageSearch, Query: query, Kind: "songs"})
			}
		})
		h.sidebarGroups(c)
		ui.Box(c.Key("platform-sidebar-footer")).Grow(1)
	})
}

// sidebarGroups draws the groups of the sidebar's navigation.
func (h *Home) sidebarGroups(c *ui.Context) {
	ui.Scroll(c.Key("fnmusic-nav")).TrackScroll(&h.navScroll).Grow(1).Margin(0, -6).Padding(0, 6).Gap(4).Children(func() {
		if h.state.Connecting() {
			h.sidebarLoading(c)
		}
	})
}

// sidebarLoading keeps the configured platform layout stable while the first
// connection and playlist request are in flight. Showing the connect CTA here
// made the sidebar flash to a different navigation tree on every launch.
func (h *Home) sidebarLoading(c *ui.Context) {
	for i, w := range []float32{56, 52, 64} {
		ui.Row(c.Key("fnmusic-nav-loading-" + fmt.Sprint(i))).Height(34).PaddingX(10).Gap(10).AlignItems(ui.Center).Children(func() {
			bone(c, 5).Size(17, 17)
			textBone(c, 13.5, 1.3).Width(w)
		})
	}
}
