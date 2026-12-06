package fnmusic

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/fnmusic/uikit"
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

// globalMaterial tells whether the host applies its material to the whole
// window, rather than only the sidebar.
func (h *Home) globalMaterial() bool {
	m, ok := h.host.(interface{ Material() string })
	if !ok {
		return false
	}
	return m.Material() != "" && m.Material() != "none"
}

// materialName is the window's global material, as the listener chose it.
func (h *Home) materialName() string {
	if m, ok := h.host.(interface{ Material() string }); ok {
		return m.Material()
	}
	return ""
}

// materialOpacity keeps the dock translucent over the window's material.
func (h *Home) materialOpacity() float32 {
	material := h.materialName()
	switch material {
	case "glass":
		return 0.18
	case "acrylic":
		return 0.24
	case "mica":
		return 0.34
	case "none":
		return 1
	}
	return 0.72
}

func (h *Home) mainWindow(c *ui.Context) {
	pl := h.host.Playback()
	if pl == nil {
		return
	}
	h.windowWidth, h.windowHeight = c.Size()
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
	if !roaming && h.globalMaterial() && c.Vibrancy() {
		theme.Surface = uikit.MaterialTint(theme.Dark, h.materialName())
		theme.Background = ui.Transparent
		theme.Border = ui.RGBA(128, 128, 128, 0.14)
	}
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
	h.theme = &theme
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
		if open && settled {
			h.nowPlayingLayer(c, open, settled)
			if message := h.host.TakeToast(); message != "" {
				c.Toast(message)
			}
			return
		}
		h.shellFrame(c, p, h.shellNavigation(), roaming)
		h.playerBar(c)
		h.nowPlayingLayer(c, open, settled)
		// Last, so the confirmations cover the player bar and the queue.
		if h.state != nil && h.state.Connected() {
			h.dialogs(c)
		}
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
		if h.route.Page != PageSettings {
			h.focusSearch(c)
		}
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

func (h *Home) pageTopEdge(c *ui.Context) {
	top, _ := h.insets(c)
	edge := ui.Box(c.Key("platform-top-edge")).Absolute().Top(0).Left(0).Right(0).Height(top).
		Material(glass.ScrollEdge{Hard: true, Background: h.pal.bg})
	edge.Opacity(edgeShown(edge, h.underTop))
}

func (h *Home) pageTop(c *ui.Context, navigation shell) {
	colors := h.pal
	titleBar := c.TitleBar()
	hidden := h.sidebarMode == "hidden"
	ui.Row(c.Key("page-navigation")).Absolute().Top(0).Left(0).Right(0).Height(topBar(c)).
		Padding(0, titleBar.Right, 0, titleBar.Left+uikit.Space2).AlignItems(ui.Center).DragWindow().Children(func() {
		if !hidden {
			h.sidebarToggle(c)
			ui.Box(c).Width(4)
		}
		back := iconButton(c.Key("platform-back"), iconBack, 18, colors.muted, "返回").Disabled(!h.CanBack())
		if !h.CanBack() {
			back.Opacity(0.35)
		}
		if back.Clicked() {
			h.Back()
			h.host.Invalidate()
		}
		if h.CanForward() && iconButton(c.Key("platform-forward"), iconForward, 18, colors.muted, "前进").Clicked() {
			h.Forward()
			h.host.Invalidate()
		}
		if h.sidebarMode == "" {
			if h.route.Page == PageSettings {
				uikit.RailButton(c, h.uikitPalette(), navigation.Music[0])
			}
			return
		}
		ui.Box(c).Width(uikit.Space2)
		style := h.uikitPalette()
		if hidden {
			for _, item := range navigation.Music {
				uikit.RailButton(c, style, item)
			}
		}
		ui.Box(c).Width(uikit.Space2)
		navigation.Account(c)
		if navigation.Search != nil {
			h.navigationSearch(c, navigation.Search)
		}
	})
	if h.route.Page != PageSettings {
		ui.Row(c.Key("page-settings")).Absolute().Top(0).Right(titleBar.Right + 8).Height(topBar(c)).AlignItems(ui.Center).Children(func() {
			uikit.RailButton(c, h.uikitPalette(), navigation.Settings)
		})
	}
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
