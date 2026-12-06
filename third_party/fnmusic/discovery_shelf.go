package fnmusic

import (
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) discoverBanners(c *ui.Context, featured []discoveryBanner) {
	bannerColors := [][2]ui.Color{
		{ui.Hex("#13d7b3"), ui.Hex("#36c9a9")},
		{ui.Hex("#a88bf6"), ui.Hex("#8068d9")},
	}
	count := min(len(bannerColors), len(featured))
	if count == 0 {
		return
	}
	width, _ := c.Size()
	innerWidth := width - h.sideWidth() - 2*pagePad
	coverSize := min(112, max(54, (innerWidth-16*float32(count-1))/float32(count)*0.35))
	ui.Row(c).Gap(16).Margin(0, 0, 26, 0).Children(func() {
		for index, item := range featured[:count] {
			playlist := item.playlist
			colors := bannerColors[index]
			title := playlistDisplayName(playlist)
			banner := ui.ButtonBase(c.Key(playlist.ID)).Height(144).Grow(1).Basis(0).MinWidth(0).
				Padding(14).Gap(10).Radius(16).AlignItems(ui.Center).Label("播放歌单：" + title).
				Cursor(ui.CursorPointer)
			bright := colors[1]
			if banner.Hovered() || banner.FocusVisible() {
				bright = bright.Mix(white, 0.18)
			}
			banner.Gradient(colors[0], banner.AnimateColor("banner-glow", bright, ui.Snappy), 0)
			discoveryCardMotion(banner)
			banner.Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(8).Children(func() {
					ui.Text(c, title).FontSize(20).FontWeight(800).TextColor(ui.Hex("#101418")).MaxLines(2)
					if item.caption != "" {
						ui.Text(c, item.caption).FontSize(13).FontWeight(600).TextColor(ui.Hex("#101418")).SingleLine()
					}
					ui.Box(c).Size(38, 30).Radius(15).Background(ui.Hex("#111519")).Center().Children(func() {
						ui.Icon(c, iconPlaySolid).Size(14, 14).TextColor(colors[0])
					})
				})
				cover := h.coverAtSize(c, playlist.Cover(), coverSize, 10).Shrink(0)
				pose := ui.Pose{}
				if banner.Hovered() || banner.FocusVisible() {
					pose = ui.Pose{Scale: 1.06, X: -2}
				}
				cover.AnimatePose(pose, ui.Snappy)
			})
			banner.OnClick(func() { h.playChartTrack(playlist, 0) })
		}
	})
}

func (h *Home) treasureShelf(c *ui.Context, playlists []pluginapi.Playlist) {
	const cardWidth = 162
	h.sectionRow(c, "宝藏歌单库", "")
	h.discoveryStrip(c.Key("treasure"), &h.treasureScroll, "歌单", len(playlists), cardWidth, cardWidth+62, func(c *ui.Context, index int) {
		playlist := playlists[index]
		card := ui.Box(c).Width(cardWidth).Shrink(0)
		if playlistGroup(playlist.Ref) == personalPlaylist {
			card.ContextMenu(func(menu *ui.Menu) { h.playlistMenu(menu, playlist) })
		}
		card.Children(func() { h.discoveryCoverCard(c, playlist) })
	})
}

const discoveryStripGap = 16

type loopStrip struct {
	scroll ui.ScrollState
	period float32
}

func (strip *loopStrip) position(period float32) {
	if strip.period != period {
		strip.period = period
		strip.scroll.X = 2 * period
		return
	}
	if period > 0 && !strip.scroll.Scrolling() {
		for strip.scroll.X < 2*period {
			strip.scroll.X += period
		}
		for strip.scroll.X >= 3*period {
			strip.scroll.X -= period
		}
	}
}

func (h *Home) discoveryStrip(c *ui.Context, strip *loopStrip, name string, count int, cardWidth, height float32, render func(*ui.Context, int)) {
	palette := paletteFor(c.Theme())
	const arrowWidth = 32
	width, _ := c.Size()
	visible := width - h.sideWidth() - 2*pagePad
	stride := cardWidth + discoveryStripGap
	period, copies := float32(0), 1
	if count > 1 && float32(count)*stride-discoveryStripGap > visible+0.5 {
		period, copies = float32(count)*stride, 5
	}
	strip.position(period)
	scroll := &strip.scroll
	ui.Row(c).AlignItems(ui.Start).Margin(0, -arrowWidth, 28, -arrowWidth).Children(func() {
		iconButton(c.Key("left"), iconBack, 16, palette.muted, "向左滚动"+name).
			Margin((min(height, cardWidth)-arrowWidth)/2, 0, 0, 0).Disabled(period == 0).OnClick(func() {
			scroll.ScrollTo(max(0, scroll.X-stride), 0, ui.Smooth)
		})
		ui.ScrollHorizontal(c.Key("strip")).Grow(1).Basis(0).MinWidth(0).Height(height).Scrollbars(false).
			TrackScroll(scroll).AlignItems(ui.Start).Gap(discoveryStripGap).Padding(6, 0, 0, 0).Children(func() {
			for slot := range copies * count {
				ui.Column(c.Key(slot)).Width(cardWidth).MinWidth(0).Shrink(0).Children(func() { render(c, slot%count) })
			}
		})
		iconButton(c.Key("right"), iconForward, 16, palette.muted, "向右滚动"+name).
			Margin((min(height, cardWidth)-arrowWidth)/2, 0, 0, 0).Disabled(period == 0).OnClick(func() {
			scroll.ScrollTo(min(scroll.MaxX, scroll.X+stride), 0, ui.Smooth)
		})
	})
}

func (h *Home) featuredCharts(c *ui.Context, charts []pluginapi.Playlist) {
	width, _ := c.Size()
	available := width - h.sideWidth() - 2*pagePad
	columns := 2
	if available < 660 || len(charts) == 1 {
		columns = 1
	}
	cardWidth := max(240, (available-float32(columns-1)*discoveryStripGap)/float32(columns))
	h.sectionRow(c, "榜单精选", "")
	h.discoveryStrip(c.Key("charts"), &h.chartScroll, "榜单", len(charts), cardWidth, 136, func(c *ui.Context, index int) {
		h.chartPreviewCard(c, charts[index])
	})
}

func discoveryCardMotion(card ui.Element) {
	pose := ui.Pose{}
	if card.Pressed() {
		pose.Scale = 0.98
	} else if card.Hovered() || card.FocusVisible() {
		pose.Y = -3
	}
	card.AnimatePose(pose, ui.Snappy)
}
