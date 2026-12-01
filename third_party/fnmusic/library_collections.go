package fnmusic

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// libraryCollections shows the playlists that used to fill the sidebar as
// page cards, with charts kept apart by their preview layout.
func (h *Home) libraryCollections(c *ui.Context) {
	if h == nil || h.state == nil {
		return
	}
	var playlists, charts []pluginapi.Playlist
	for _, pl := range h.state.Playlists() {
		if isChartPlaylist(pl) {
			charts = append(charts, pl)
		} else {
			playlists = append(playlists, pl)
		}
	}
	h.playlistCardSection(c, "歌单", playlists)
	if len(charts) > 0 {
		h.sectionRow(c, "榜单精选", fmt.Sprintf("%d 个", len(charts)))
		cols := 2
		ui.Grid(c).Columns(cols).GapX(16).GapY(16).Margin(0, 0, 32, 0).Children(func() {
			for _, pl := range charts {
				ui.Box(c.Key(fmt.Sprintf("library-chart-%d", pl.ID))).Children(func() {
					h.chartPreviewCard(c, pl)
				})
			}
		})
	}
}

func (h *Home) playlistCardSection(c *ui.Context, title string, playlists []pluginapi.Playlist) {
	if len(playlists) == 0 {
		return
	}
	h.sectionRow(c, title, fmt.Sprintf("%d 个", len(playlists)))
	cols, width := h.playlistCardWidth(c)
	ui.Grid(c).Columns(cols).GapX(20).GapY(24).Margin(0, 0, 32, 0).Children(func() {
		for _, pl := range playlists {
			pl := pl
			key := fmt.Sprintf("library-playlist-%d", pl.ID)
			card := ui.Box(c.Key(key)).Width(width)
			if playlistGroup(pl.Ref) == personalPlaylist {
				card.ContextMenu(func(m *ui.Menu) {
					h.playlistMenu(m, pl)
				})
			}
			card.Children(func() {
				sub := ""
				if pl.TrackCount > 0 {
					sub = fmt.Sprintf("%d 首", pl.TrackCount)
				}
				open := func() { h.navigate(Route{Page: PagePlaylist, ID: pl.ID}) }
				if h.coverCard(c, playlistDisplayName(pl), pl.Cover(), 0, sub, func() { h.playDiscoverPlaylist(pl.ID) }) {
					open()
				}
			})
		}
	})
}

func (h *Home) sectionRow(c *ui.Context, title, count string) {
	p := paletteFor(c.Theme())
	ui.Row(c).AlignItems(ui.Center).Margin(4, 0, 14, 0).Children(func() {
		ui.Text(c, title).FontSize(19).FontWeight(700).LetterSpacing(-0.3).Grow(1)
		if count != "" {
			ui.Text(c, count).FontSize(12).TextColor(p.muted)
		}
	})
}
