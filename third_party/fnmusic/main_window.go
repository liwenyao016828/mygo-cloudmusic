package fnmusic

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/eq"
)

type playbackView struct {
	fullscreen                    playbackFullscreen
	pal                           palette
	settings                      pluginapi.Presentation
	volume                        float64
	volumeOpen                    bool
	mutedFrom                     float64
	barScrub                      scrubState
	npScrub                       scrubState
	nowPlaying                    bool
	npOpen                        bool
	npChangedAt                   time.Time
	npPane                        int
	npPaneTop                     float32
	lyricScroll                   ui.ScrollState
	lyricGlide                    lyricGlide
	lyricAt                       int
	lyricTrack                    int64
	queueList                     ui.ListState
	queueAt                       int
	backdropCache                 backdropCache
	npArt                         pluginapi.DecodedArtwork
	npCoverState                  coverState
	wallState                     wallState
	castOpen                      bool
	eqOpen                        bool
	eqUI                          eqUIState
	eqSettings                    eq.Settings
	desktopLyrics                 pluginapi.DesktopLyricsState
	desktopLyricsTrackID          int64
	desktopLyricsShownAt          int
	desktopLyricsPreviousAt       int
	desktopLyricsScrollGeneration int
}

func (h *Home) closePlaybackView() {
	h.fullscreen.restore()
	if h.npOpen {
		h.host.SetMainWindowButtonsTheme(mygo.ThemeSystem)
	}
	h.npOpen, h.volumeOpen, h.castOpen, h.eqOpen = false, false, false, false
	h.nowPlaying = false
	h.eqUI.saveOpen, h.eqUI.deleteOpen, h.eqUI.autoeqOpen = false, false, false
	h.eqUI.autoeqLoading, h.eqUI.autoeqBusy = false, ""
}

func (h *Home) mainWindow(c *ui.Context) {
	pl := h.host.Playback()
	if pl == nil {
		return
	}
	h.settings = h.host.Presentation()
	h.volume = h.host.Volume()
	if h.host.EqualizerAvailable() {
		h.eqSettings = h.host.EqualizerSettings()
	}

	root := ui.Box(c).Fill()
	theme := *c.Theme()
	roaming := h.route.Page == PageRoam && h.state.Connected()
	var roamColor, onRoam ui.Color
	if roaming {
		roamColor = h.roamColor(root, pl.Current(), theme.Background)
		onRoam = roamForeground(roamColor)
		if onRoam == white {
			theme = *ui.DarkTheme()
		} else {
			theme = *ui.LightTheme()
		}
	}
	// Apply the listener's theme color choice before deriving the palette,
	// so accent, its hover/pressed states and derived colors follow it.
	accent := themeColor(h.themeColor, theme.Dark)
	if roaming {
		accent = onRoam
	}
	theme.Accent = accent
	theme.AccentHover = accent.Mix(ui.RGB(255, 255, 255), 0.10)
	theme.AccentPressed = accent.Mix(ui.RGB(0, 0, 0), 0.12)
	theme.AccentText = onAccentColor(accent)
	theme.Selection = accent.Alpha(0.3)
	h.pal = paletteFor(&theme)
	if roaming {
		root.Gradient(roamColor, roamColor.Mix(onRoam, 0.04), 0)
		h.pal.bg, h.pal.sidebar, h.pal.text = roamColor, roamColor.Mix(onRoam, 0.06), onRoam
		h.pal.muted, h.pal.faint = onRoam.Alpha(0.82), onRoam.Alpha(0.62)
		theme.Background, theme.Surface = h.pal.bg, h.pal.sidebar
		theme.Text, theme.TextMuted = h.pal.text, h.pal.muted
		theme.SurfaceHover, theme.SurfacePressed = h.pal.hover.Over(h.pal.bg), h.pal.press.Over(h.pal.bg)
		theme.Border = h.pal.hairline
	}
	p := h.pal
	c.SetTheme(&theme)
	h.shortcuts(c, pl)

	if c.Vibrancy() {
		c.Root().Background(ui.Transparent)
	}
	if !c.Focused(h.searchInput) {
		root.OnShortcut(0, ui.KeySpace, pl.TogglePlay)
		c.OnShortcut(0, ui.KeySpace, pl.TogglePlay)
	}
	open, settled := h.npState(c)
	h.autoExpandNowPlaying(c)
	root.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			if open && settled {
				return
			}
			if width := h.sideWidth(); width > 0 {
				side := ui.Column(c).Width(width)
				if roaming || !c.Vibrancy() {
					side.Background(p.sidebar)
				}
				side.Children(func() {
					_, bottom := h.insets(c)
					if h.sidebarMode == "collapse" {
						ui.Column(c).Fill().Padding(topBar(c), 8, bottom+12, 8).Gap(8).AlignItems(ui.Center).Children(func() {
							if h.state.Connected() {
								h.railNavItem(c, iconRadio, "推荐", Route{Page: PageRoam})
								h.railNavItem(c, iconPlay, "发现", Route{Page: PageLibrary})
								h.railNavItem(c, iconHeart, "我喜欢", FavoritesRoute())
								h.railNavItem(c, iconClock, "最近播放", Route{Page: PagePlaylist, ID: backend.RecentID})
							} else {
								h.railNavItem(c, iconServer, "连接", Route{Page: PageLibrary})
							}
						})
						if c.TitleBar().Left == 0 {
							ui.Row(c.Key("rail-header")).Absolute().Top(0).Left(0).Right(0).Height(topBar(c)).Center().Children(func() {
								h.sidebarToggle(c)
							})
						}
					} else {
						ui.Row(c.Key("sidebar-header")).Absolute().Top(0).Left(c.TitleBar().Left + 8).Right(8).Height(topBar(c)).AlignItems(ui.Center).Justify(ui.End).DragWindow().Children(func() {
							h.sidebarToggle(c)
						})
						ui.Column(c).Fill().Padding(topBar(c)+4, 14, bottom+12, 14).Children(func() {
							h.sidebar(c)
						})
					}
				})
			}
			main := ui.Box(c.Key("main")).Grow(1).MinWidth(0)
			if !roaming {
				main.Background(p.bg)
			}
			if h.sideWidth() > 0 {
				main.BorderWidth(0, 0, 0, 1).BorderColor(p.hairline)
			}
			main.Children(func() {
				h.Content(c)
				h.pageTop(c)
			})
		})
		h.playerBar(c)
		h.nowPlayingLayer(c, open, settled)
	})
	if message := h.host.TakeToast(); message != "" {
		c.Toast(message)
	}
}

func (h *Home) shortcuts(c *ui.Context, pl pluginapi.PlaybackControls) {
	back := func() {
		if h.nowPlaying {
			h.nowPlaying = false
			return
		}
		h.Back()
		h.host.Invalidate()
	}
	forward := func() {
		h.Forward()
		h.host.Invalidate()
	}
	c.OnShortcut(0, ui.KeyBack, back)
	c.OnShortcut(0, ui.KeyForward, forward)
	c.OnShortcut(ui.Cmd, ui.KeyBracketLeft, back)
	c.OnShortcut(ui.Cmd, ui.KeyBracketRight, forward)
	c.OnShortcut(ui.Cmd, ui.KeyF, func() {
		h.nowPlaying = false
		h.searchInput.Focus(c)
	})
	if h.nowPlaying {
		c.OnShortcut(0, ui.KeyEscape, func() {
			if !h.fullscreen.escape() {
				h.nowPlaying = false
			}
		})
		if pl.Current() != nil {
			for i, tab := range h.npTabs() {
				c.OnShortcut(ui.Cmd, ui.Key1+ui.Key(i), func() { h.choosePane(tab.pane) })
			}
		}
	}
}

func (h *Home) pageTop(c *ui.Context) {
	top, _ := h.insets(c)
	p := h.pal
	edge := ui.Box(c.Key("platform-top-edge")).Absolute().Top(0).Left(0).Right(0).Height(top).
		DragWindow().Material(glass.ScrollEdge{Hard: true, Background: p.bg})
	edge.Opacity(edgeShown(edge, h.underTop))
	hidden := h.sidebarMode == "hidden"
	needsExpand := h.sidebarMode == "collapse" && c.TitleBar().Left > 0
	ui.Row(c.Key("page-navigation")).Absolute().Top(0).Left(max(20, c.TitleBar().Left+8-h.sideWidth())).Height(topBar(c)).AlignItems(ui.Center).Children(func() {
		if needsExpand {
			h.sidebarToggle(c)
		}
		back := iconButton(c.Key("platform-back"), iconBack, 18, p.muted, "返回").Disabled(!h.CanBack())
		if !h.CanBack() {
			back.Opacity(0.35)
		}
		if back.Clicked() {
			h.Back()
			h.host.Invalidate()
		}
		if iconButton(c.Key("platform-forward"), iconForward, 18, p.muted, "前进").Disabled(!h.CanForward()).Clicked() {
			h.Forward()
			h.host.Invalidate()
		}
		if hidden {
			ui.Box(c).Width(10)
			if h.state.Connected() {
				h.railNavItem(c, iconRadio, "推荐", Route{Page: PageRoam})
				h.railNavItem(c, iconPlay, "发现", Route{Page: PageLibrary})
				h.railNavItem(c, iconHeart, "我喜欢", FavoritesRoute())
				h.railNavItem(c, iconClock, "最近播放", Route{Page: PagePlaylist, ID: backend.RecentID})
			}
		}
		ui.Box(c).Width(240).Margin(0, 0, 0, 12).Children(func() {
			h.searchField(c, "搜索音乐", func(query string) {
				if query = strings.TrimSpace(query); query != "" {
					h.navigate(Route{Page: PageSearch, Query: query, Kind: "songs"})
				}
			})
		})
	})
	ui.Row(c.Key("page-settings")).Absolute().Top(0).Right(c.TitleBar().Right + 8).Height(topBar(c)).Gap(8).AlignItems(ui.Center).Children(func() {
		if iconButton(c.Key("platform-settings"), iconSettings, 18, p.muted, "设置").Clicked() {
			h.openSettingsPage()
		}
	})
}

func (h *Home) sidebarToggle(c *ui.Context) {
	mode, label := "collapse", "折叠侧边栏"
	if h.sidebarMode == "collapse" {
		mode, label = "", "展开侧边栏"
	}
	button := iconButton(c.Key("sidebar-toggle"), iconSidebar, 17, h.pal.muted, label)
	button.Tooltip(label).OnClick(func() { h.setSidebarMode(mode) })
}

func (h *Home) savePresentation() {
	s := h.settings
	h.host.SetLyricsPresentation(s.LyricsStage, s.StageStyle, s.StageSparks)
}

func bitmap(art pluginapi.DecodedArtwork) *ui.Bitmap {
	if art == nil {
		return nil
	}
	return art.Bitmap()
}

func (h *Home) songMenu(c *ui.Context, tr *pluginapi.Track, size float32, color ui.Color) ui.Element {
	button := iconButton(c, iconMore, size, color, "更多")
	button.Menu(h.songItems(tr, 0))
	return button
}

func (h *Home) songItems(tr *pluginapi.Track, _ int64) func(*ui.Menu) {
	return func(m *ui.Menu) {
		if m.Item("复制歌名").Chosen() {
			h.host.CopyText(tr.Name)
		}
		if m.Item("复制歌名和歌手").Chosen() {
			h.host.CopyText(tr.Name + " - " + tr.ArtistNames())
		}
		m.Separator()
		if m.Item("复制链接").Chosen() {
			h.host.CopyText("")
		}
		if h.state != nil && h.state.Connected() && h.state.FolderViewEnabled() && tr.Ref != "" && m.Item("在文件夹中查看").Chosen() {
			h.locateTrack(tr)
		}
		if h.state != nil && h.state.Connected() && h.state.FolderViewEnabled() && tr.Ref != "" && m.Item("删除…").Chosen() {
			h.RequestDeleteTracks([]pluginapi.Track{*tr})
		}
		linked := tr.Album.ID != 0
		for _, artist := range tr.Artists {
			linked = linked || artist.ID != 0
		}
		if linked {
			m.Separator()
		}
		for _, artist := range tr.Artists {
			if artist.ID != 0 && m.Item("查看歌手："+artist.Name).Chosen() {
				h.showRoute(Route{Page: "artist", Kind: "artist", ID: artist.ID})
			}
		}
		if tr.Album.ID != 0 && m.Item("查看专辑："+tr.Album.Name).Chosen() {
			h.showRoute(Route{Page: "album", Kind: "album", ID: tr.Album.ID})
		}
	}
}

const heartRadio = "heart"

func radioLabel(name string) string {
	switch name {
	case heartRadio:
		return "心动模式"
	case "fm:DEFAULT":
		return "私人 FM · 推荐"
	case "fm:FAMILIAR":
		return "私人 FM · 熟悉"
	case "fm:EXPLORE":
		return "私人 FM · 探索"
	default:
		return "私人 FM"
	}
}

func (h *Home) exitRadio() {
	pl := h.host.Playback()
	if name := pl.Radio(); name != "" {
		pl.EndRadio()
		label := "私人 FM"
		if name == heartRadio {
			label = "心动模式"
		}
		h.host.Toast("已退出" + label)
	}
}
