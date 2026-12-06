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
	username := strings.TrimSpace(toConnectionConfig(h.state.Config()).Username)
	if username == "" {
		username = "未登录"
	}
	ui.Row(c.Key("brand")).Padding(6, 0, 18, 8).Children(func() {
		h.accountRow(c, username, h.connectionStatus(), h.accountActions())
	})
	ui.Scroll(c.Key("fnmusic-nav")).TrackScroll(&h.navScroll).Grow(1).Margin(0, -6).Padding(0, 6).Gap(9).Children(func() {
		if h.state.Connecting() {
			h.sidebarLoading(c)
		} else if !h.state.Connected() {
			h.navItem(c, iconServer, "连接飞牛音乐", Route{Page: PageLibrary})
		} else {
			h.navItem(c, iconRadio, "推荐", Route{Page: PageRoam})
			h.navItem(c, iconPlay, "发现", Route{Page: PageLibrary})
			h.navItem(c, iconHeart, "我喜欢", FavoritesRoute())
			h.navItem(c, iconClock, "最近播放", Route{Page: PagePlaylist, ID: backend.RecentID})
		}
		if h.route.Page == PageSearch || h.route.Page == PageSearchAlbums || h.route.Page == PageSearchArtists {
			h.navItem(c, iconSearch, "搜索结果", h.route)
		}
	})
}

func (h *Home) connectionStatus() string {
	switch {
	case h.state.Connecting():
		return "正在连接…"
	case h.state.Connected():
		return "已连接"
	case h.state.Error() != nil:
		return "连接失败"
	}
	return "未连接"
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
