package fnmusic

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
)

func FavoritesRoute() Route {
	return Route{Page: PagePlaylist, ID: backend.FavoritesID}
}

func ArtistSongsRoute(id int64, ref string) Route {
	return Route{Page: PagePlaylist, ID: id, Kind: backend.KindArtist, Query: ref}
}

func (h *Home) CloseTransient() {
	if h == nil {
		return
	}
	h.accountOpen = false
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
	h.searchField(c, "搜索歌曲、歌手、播客", func(query string) {
		if query = strings.TrimSpace(query); query != "" {
			h.navigate(Route{Page: PageSearch, Query: query, Kind: "songs"})
		}
	})
	ui.Scroll(c.Key("fnmusic-nav")).TrackScroll(&h.navScroll).Grow(1).Margin(0, -6).Padding(0, 6).Gap(4).Children(func() {
		if h.state.Connecting() {
			h.sidebarLoading(c)
		} else if !h.state.Connected() {
			h.navItem(c, iconServer, "连接飞牛音乐", Route{Page: PageLibrary})
		} else {
			h.navItem(c, iconNote, "音乐库", Route{Page: PageLibrary})
			h.navItem(c, iconHeart, "我喜欢", FavoritesRoute())
			h.navItem(c, iconClock, "最近播放", Route{Page: PagePlaylist, ID: backend.RecentID})
		}
		if h.route.Page == PageSearch || h.route.Page == PageSearchAlbums || h.route.Page == PageSearchArtists {
			h.navItem(c, iconSearch, "搜索结果", h.route)
		}
	})
	cfg := toConnectionConfig(h.state.Config())
	username, status := cfg.Username, "未连接"
	if h.state.Connecting() {
		if username == "" {
			username = "飞牛音乐"
		}
		status = "正在连接…"
	}
	if username == "" {
		username = "飞牛音乐（未连接）"
	}
	connected := h.state.Connected()
	if connected {
		if username == "飞牛音乐（未连接）" {
			username = "飞牛音乐"
		}
		status = "飞牛音乐"
		if err := h.state.Error(); err != nil {
			status = "连接失败"
		}
	} else if err := h.state.Error(); err != nil {
		status = "连接失败"
	}
	actions := h.accountActions()
	h.accountRow(c, username, status, actions)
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
