package fnmusic

import (
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/fnmusic/uikit"
)

type shell struct {
	Account  func(c *ui.Context)
	Search   func(c *ui.Context)
	Music    []uikit.NavItem
	Settings uikit.NavItem
	Sidebar  []uikit.NavGroup
}

func (h *Home) shellFrame(c *ui.Context, colors palette, navigation shell) {
	railWidth, sidebarWidth := h.navigationWidths()
	style := h.uikitPalette()

	ui.Row(c.Key("platform-shell")).Fill().AlignItems(ui.Stretch).Children(func() {
		if railWidth > 0 {
			rail := ui.Column(c.Key("platform-rail")).Width(railWidth).Shrink(0).
				Padding(topBar(c)+uikit.Space2, 0, uikit.Space2, 0).Gap(uikit.Space1).AlignItems(ui.Center)
			if !c.Vibrancy() {
				rail.Background(colors.sidebar)
			}
			rail.Children(func() {
				for _, item := range navigation.Music {
					uikit.RailButton(c, style, item)
				}
			})
		}
		if sidebarWidth > 0 {
			side := ui.Column(c.Key("platform-sidebar")).Width(sidebarWidth).Shrink(0).Padding(topBar(c), 0, 0, 0)
			if !c.Vibrancy() {
				side.Background(colors.sidebar)
			}
			side.Children(func() {
				if railWidth == 0 {
					ui.Row(c.Key("sidebar-header")).Height(48).PaddingX(uikit.Space3).AlignItems(ui.Center).Children(func() {
						navigation.Account(c)
						ui.Box(c).Grow(1)
						if navigation.Search != nil {
							h.navigationSearch(c, navigation.Search)
						}
					})
				}
				uikit.Sidebar(c, style, navigation.Sidebar)
				if railWidth == 0 {
					ui.Box(c).Grow(1)
					ui.Column(c.Key("sidebar-footer")).Padding(0, uikit.Space3, uikit.Space2, uikit.Space3).Children(func() {
						uikit.NavRow(c, style, navigation.Settings)
					})
				}
			})
		}
		contentBg := colors.bg
		if h.globalMaterial() && c.Vibrancy() {
			contentBg = ui.Transparent
		}
		main := ui.Box(c.Key("main")).Grow(1).MinWidth(0).Background(contentBg)
		if railWidth > 0 || sidebarWidth > 0 {
			main.BorderWidth(0, 0, 0, 1).BorderColor(colors.hairline)
		}
		main.Children(func() {
			h.Content(c)
			h.pageTopEdge(c)
		})
	})
	h.pageTop(c, navigation)
}

// uikitPalette is the palette of the design system, for the components
// that take one.
func (h *Home) uikitPalette() uikit.Palette {
	return uikit.Theme{}.Palette(h.resolvedTheme())
}

// resolvedTheme is the theme the view resolved for the last build, which
// the design system's components draw with.
func (h *Home) resolvedTheme() *ui.Theme {
	if h.theme != nil {
		return h.theme
	}
	return ui.LightTheme()
}
