package fnmusic

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) discoverPage(c *ui.Context) {
	playlists := h.state.Playlists()
	groups := groupPlaylists(playlists)
	catalog := h.state.Catalog()
	rows := []func(*ui.Context){func(c *ui.Context) {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Margin(0, 0, 14, 0).Children(func() {
			ui.Text(c, "音乐库").FontSize(24).FontWeight(700).Grow(1)
			actionPill(c, "library-tracks", iconNote, "全部歌曲", false).OnClick(func() { h.navigate(Route{Page: PageLibrary, Kind: "tracks"}) })
			if iconButton(c.Key("discover-refresh"), iconReload, 17, paletteFor(c.Theme()).muted, "刷新音乐库").
				Disabled(catalog.discoveryRefreshing).Clicked() {
				h.refreshDiscovery(catalog)
			}
		})
	}}
	var charts []pluginapi.Playlist
	for _, playlist := range playlists {
		if isChartPlaylist(playlist) {
			charts = append(charts, playlist)
		}
	}
	featured := h.discoveryBanners(slices.Concat(groups[recommendedPlaylist], groups[accountPlaylist], groups[publicPlaylist]), charts)
	if len(featured) > 0 {
		rows = append(rows, func(c *ui.Context) {
			h.discoverBanners(c, featured)
		})
	}
	// 宝藏歌单库 contains the public and saved lists the provider already
	// returned. They stay out of the sidebar, but the shelf still scrolls them.
	shelf := slices.DeleteFunc(slices.Concat(groups[publicPlaylist], groups[accountPlaylist], groups[personalPlaylist], groups[recommendedPlaylist]), isChartPlaylist)
	if len(shelf) > 0 {
		rows = append(rows, func(c *ui.Context) { h.treasureShelf(c, shelf) })
	}
	if len(charts) > 0 {
		rows = append(rows, func(c *ui.Context) { h.featuredCharts(c, charts) })
	}
	hot, fresh := h.hotAndNewCharts(charts)
	if len(hot) > 0 || len(fresh) > 0 {
		rows = append(rows, func(c *ui.Context) {
			if w, _ := c.Size(); w-h.sideWidth() < 760 {
				ui.Column(c).Gap(24).Children(func() {
					h.chartSongList(c.Key("hot"), hot)
					h.chartSongList(c.Key("fresh"), fresh)
				})
				return
			}
			ui.Row(c).Gap(28).AlignItems(ui.Start).Children(func() {
				h.chartSongList(c.Key("hot"), hot)
				h.chartSongList(c.Key("fresh"), fresh)
			})
		})
	}
	if len(playlists) == 0 {
		rows = append(rows, func(c *ui.Context) {
			ui.Text(c, "当前账号没有可用的推荐或榜单").FontSize(14).TextColor(paletteFor(c.Theme()).muted)
		})
	}

	top, bottom := h.insets(c)
	h.underTop, h.underBottom = true, true
	ui.List(c.Key("online-discovery"), &h.platformCardList, len(rows), func(i int) {
		ui.Column(c).Children(func() {
			if i == 0 {
				h.startMark(c)
			}
			rows[i](c)
			if i == len(rows)-1 {
				h.endMark(c)
			}
		})
	}).Grow(1).Padding(top+pageGap, pagePad, bottom+48, pagePad).ScrollbarInsets(top, 0, bottom, 0)
}

type discoveryHotChart struct {
	id      int64
	refresh bool
}

func (hot *discoveryHotChart) selectChart(charts []pluginapi.Playlist) (pluginapi.Playlist, bool) {
	if len(charts) == 0 {
		return pluginapi.Playlist{}, false
	}
	current := slices.IndexFunc(charts, func(chart pluginapi.Playlist) bool { return chart.ID == hot.id })
	if current < 0 {
		current = rand.IntN(len(charts))
	} else if hot.refresh && len(charts) > 1 {
		current = (current + 1 + rand.IntN(len(charts)-1)) % len(charts)
	}
	hot.id, hot.refresh = charts[current].ID, false
	return charts[current], true
}

type discoveryBanner struct {
	playlist pluginapi.Playlist
	caption  string
}

func (h *Home) discoveryBanners(playlists, charts []pluginapi.Playlist) []discoveryBanner {
	var banners []discoveryBanner
	daily := slices.IndexFunc(playlists, func(playlist pluginapi.Playlist) bool {
		return strings.HasPrefix(playlist.Ref, "online:playlist:daily:")
	})
	if daily >= 0 {
		banners = append(banners, discoveryBanner{playlist: playlists[daily]})
	} else {
		for _, playlist := range playlists {
			if !isChartPlaylist(playlist) && !strings.HasPrefix(playlist.Ref, "online:playlist:hot:") {
				banners = append(banners, discoveryBanner{playlist: playlist, caption: "歌单推荐"})
				break
			}
		}
	}
	if playlist, ok := h.discoveryHot.selectChart(charts); ok {
		banners = append(banners, discoveryBanner{playlist: playlist, caption: "热门推荐"})
	} else if hot := slices.IndexFunc(playlists, func(playlist pluginapi.Playlist) bool {
		return strings.HasPrefix(playlist.Ref, "online:playlist:hot:")
	}); hot >= 0 {
		banners = append(banners, discoveryBanner{playlist: playlists[hot]})
	}
	return banners
}

// hotAndNewCharts picks the two chart groups by the names the provider sends.
// Their preview rows are real tracks, not generated placeholders.
func (h *Home) hotAndNewCharts(charts []pluginapi.Playlist) (hot, fresh []pluginapi.Playlist) {
	for _, pl := range charts {
		name := playlistDisplayName(pl)
		switch {
		case strings.Contains(name, "新歌"):
			if len(fresh) == 0 || name == "新歌榜" {
				fresh = []pluginapi.Playlist{pl}
			}
		case strings.Contains(name, "热歌") || strings.Contains(name, "热播"):
			if len(hot) == 0 || name == "热歌榜" {
				hot = []pluginapi.Playlist{pl}
			}
		}
	}
	if len(hot) == 0 {
		for _, pl := range charts {
			if len(fresh) == 0 || fresh[0].ID != pl.ID {
				hot = []pluginapi.Playlist{pl}
				break
			}
		}
	}
	if len(fresh) == 0 {
		for _, pl := range charts {
			if !slices.ContainsFunc(hot, func(v pluginapi.Playlist) bool { return v.ID == pl.ID }) {
				fresh = append(fresh, pl)
				break
			}
		}
	}
	return hot, fresh
}

func (h *Home) refreshDiscovery(catalog *Catalog) {
	catalog.discoveryRefreshing = true
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		_, err := h.state.LoadPlaylists(ctx)
		h.postCurrent(gen, func() {
			catalog.discoveryRefreshing = false
			if err != nil {
				h.host.Toast("刷新在线发现失败")
			} else {
				h.discoveryHot.refresh = true
				clear(catalog.discoveryPreviews)
				for id, list := range catalog.Lists {
					if list.Spec.Kind == ListPlaylist && playlistGroup(list.Spec.Ref) != personalPlaylist {
						catalog.Refresh(id)
					}
				}
			}
			h.host.Invalidate()
		})
	}()
}

func (h *Home) openDiscoverPlaylist(id int64) {
	h.navigate(Route{Page: PagePlaylist, ID: id})
}

func (h *Home) playDiscoverPlaylist(id int64) {
	h.playDiscoveryList(h.state.Catalog().ListFor(id), 0)
}

func (h *Home) playChartTrack(playlist pluginapi.Playlist, index int) {
	h.playDiscoveryList(h.state.Catalog().ListForRoute(playlist.ID, playlist.Kind, playlist.Ref), index)
}

func (h *Home) playDiscoveryList(list *List, index int) {
	player := h.host.Player()
	if player == nil || list == nil || list.Pages == nil {
		return
	}
	h.discoverPlayRequest++
	request, generation, route := h.discoverPlayRequest, h.state.Generation(), h.route
	list.Pages.When(index/list.Pages.PageSize(), func(loaded bool) {
		if request != h.discoverPlayRequest || generation != h.state.Generation() || h.route != route {
			return
		}
		if !loaded || list.Pages.Peek(index) == nil {
			h.host.Toast("没有可播放的歌曲")
			h.host.Invalidate()
			return
		}
		PlayList(player, list, index)
	})
}

func (h *Home) chartPreviewCard(c *ui.Context, pl pluginapi.Playlist) {
	preview := h.state.Catalog().discoveryPreview(pl.Ref)
	preview.At(0)

	p := paletteFor(c.Theme())
	title := playlistDisplayName(pl)
	card := ui.ButtonBase(c).Label(title).FocusRing(false).MinHeight(112).Padding(14).Gap(14).Radius(18).AlignItems(ui.Center).
		Border(1, p.hairline).Cursor(ui.CursorPointer)
	fill := p.sidebar
	if card.Hovered() || card.FocusVisible() {
		fill = fill.Mix(p.accent, 0.1)
	}
	card.Background(card.AnimateColor("chart-fill", fill, ui.Snappy))
	discoveryCardMotion(card)
	card.Children(func() {
		h.coverAtSize(c, pl.Cover(), 76, 9).Shrink(0)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(5).Children(func() {
			ui.Text(c, title).FontSize(14).FontWeight(700).SingleLine()
			for i := range discoveryPreviewSize {
				if tr := preview.Peek(i); tr != nil {
					track := tr
					line := ui.ButtonBase(c.Key(fmt.Sprintf("chart-%d-row-%d", pl.ID, i))).Label(track.Name).
						Height(19).PaddingX(0).Gap(7).Radius(4).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Disabled(!track.Playable())
					line.Children(func() {
						ui.Textf(c, "%d", i+1).Width(10).FontSize(12).FontWeight(700).TextColor(p.muted)
						ui.RichText(c, ui.Span{Text: tr.Name, Weight: 500},
							ui.Span{Text: "  " + tr.ArtistNames(), Color: p.muted}).
							FontSize(12).SingleLine().Shrink(1).MinWidth(0)
					})
					if line.Clicked() {
						h.playChartTrack(pl, i)
					}
				}
			}
			if preview.Peek(0) == nil && pl.TrackCount > 0 {
				ui.Textf(c, "%d 首", pl.TrackCount).FontSize(12).TextColor(p.muted)
			}
		})
		iconButton(c.Key("play-chart"), iconPlaySolid, 14, p.text, "播放"+title).OnClick(func() { h.playChartTrack(pl, 0) })
	})
	if card.Clicked() {
		h.openDiscoverPlaylist(pl.ID)
	}
}

// chartSongList draws the two-column rows from the reference: artwork beside
// the numbered song, and a play control at the right that starts that row.
func (h *Home) chartSongList(c *ui.Context, charts []pluginapi.Playlist) {
	if len(charts) == 0 {
		return
	}
	pl := charts[0]
	title := playlistDisplayName(pl)
	preview := h.state.Catalog().discoveryPreview(pl.Ref)
	preview.At(0)
	p := paletteFor(c.Theme())
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, title).FontSize(20).FontWeight(700).LetterSpacing(-0.4)
			playAll := ui.ButtonBase(c.Key("chart-play-"+title)).Size(32, 23).Radius(12).
				Background(p.press).Center().Label("播放榜单：" + title)
			playAll.Children(func() { ui.Icon(c, iconPlaySolid).Size(10, 10).TextColor(p.text) })
			if playAll.Clicked() {
				h.playChartTrack(pl, 0)
			}
		})
		if updated := h.chartUpdatedAt(pl); updated != "" {
			ui.Text(c, "更新时间："+updated).FontSize(11.5).TextColor(p.muted).Margin(0, 3, 12, 0)
		} else {
			ui.Box(c).Height(12)
		}
		for i := range discoveryPreviewSize {
			if preview.Total() >= 0 && i >= preview.Total() {
				break
			}
			index := i
			tr := preview.Peek(i)
			row := ui.ButtonBase(c.Key(fmt.Sprintf("chart-song-%d-%d", pl.ID, i))).Height(58).PaddingX(6).Radius(10).
				Gap(12).AlignItems(ui.Center).FocusRing(false)
			if tr != nil {
				row.Label("播放：" + tr.Name).Disabled(!tr.Playable())
			} else {
				row.Disabled(true)
			}
			row.Children(func() {
				if tr == nil {
					bone(c, 8).Size(48, 48)
					ui.Column(c).Grow(1).Gap(5).Children(func() {
						textBone(c, 13, 1.2).WidthPercent(55)
						textBone(c, 11, 1.2).WidthPercent(32)
					})
					return
				}
				track := *tr
				cover := ui.Box(c.Key("cover")).Size(48, 48).Radius(8)
				cover.Children(func() { h.coverFill(c, track.Album.PicURL, 120, 8) })
				ui.Textf(c, "%d", i+1).Width(16).FontSize(12).FontWeight(600).TextColor(p.faint)
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, track.Name).FontSize(13.5).FontWeight(500).SingleLine()
					ui.Text(c, track.ArtistNames()).TextColor(p.muted).FontSize(11.5).SingleLine()
				})
				play := ui.Box(c.Key("play")).Size(30, 30).Radius(15).Background(p.bg).Center().Children(func() {
					current := h.currentTrack()
					symbol := iconPlaySolid
					if current != nil && current.ID == track.ID && h.host.Playback().Playing() {
						symbol = iconPause
					}
					ui.Icon(c, symbol).Size(12, 12).TextColor(p.muted)
				})
				if row.Hovered() {
					play.Background(p.press)
				}
			})
			if row.Clicked() && tr != nil && tr.Playable() {
				if current := h.currentTrack(); current != nil && current.ID == tr.ID {
					h.host.Playback().TogglePlay()
				} else {
					h.playChartTrack(pl, index)
				}
			}
		}
	})
}

func (h *Home) chartUpdatedAt(pl pluginapi.Playlist) string {
	return strings.TrimSpace(pl.UpdateFreq)
}

func (h *Home) discoveryCoverCard(c *ui.Context, pl pluginapi.Playlist) {
	if h.coverCardWithCount(c, playlistDisplayName(pl), pl.Cover(), pl.PlayCount, pl.TrackCount, "", func() { h.playDiscoverPlaylist(pl.ID) }) {
		h.openDiscoverPlaylist(pl.ID)
	}
}
