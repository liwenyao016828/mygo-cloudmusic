package uikit

import (
	"github.com/egoist/mygo/ui"
)

// SettingsGroup is a group of settings under a heading, separated from the
// groups around it by a line rather than by a card of its own.
type SettingsGroup struct {
	// Title is the heading of the group; empty for a group without one.
	Title string
	// Rows are the settings of the group.
	Rows []func()
}

// SettingsCategory is one entry of the settings' own navigation.
type SettingsCategory struct {
	Name     string
	Selected bool
	OnClick  func()
}

// SettingsNav draws the categories of the settings, as the sidebar of the
// settings page.
func SettingsNav(c *ui.Context, p Palette, width float32, categories []SettingsCategory) {
	ui.Column(c.Key("uikit-settings-nav")).Width(width).FillHeight().
		Padding(Space3, Space4).Gap(Space1).Children(func() {
		for _, category := range categories {
			b := ui.ButtonBase(c.Key("uikit-settings-category-" + category.Name)).Height(32).
				PaddingX(Space2).Radius(RadiusControl).AlignItems(ui.Start).FocusRing(false).
				Label("设置分类 " + category.Name)
			bg := ui.Transparent
			if category.Selected {
				bg = p.Hover
			} else if b.Hovered() {
				bg = p.Hover.Alpha(0.6)
			}
			b.Background(bg)
			color := p.Text
			if category.Selected {
				color = p.Accent
			}
			b.Children(func() {
				ui.Text(c, category.Name).FontSize(FontBody).FontWeight(WeightMedium).
					TextColor(color).SingleLine()
			})
			if category.OnClick != nil && b.Clicked() {
				category.OnClick()
			}
		}
	})
}

// SettingsGroups draws the groups of the settings page: a heading, a line
// above it, and the rows of the group under it.
func SettingsGroups(c *ui.Context, p Palette, groups []SettingsGroup) {
	ui.Column(c.Key("uikit-settings-groups")).Grow(1).FillHeight().Children(func() {
		for i, group := range groups {
			if i > 0 {
				ui.Box(c).Height(1).Background(p.Hairline).Margin(0, Space5, 0, Space5)
			}
			if group.Title != "" {
				ui.Text(c, group.Title).FontSize(FontCaption).FontWeight(WeightSemi).
					TextColor(p.Muted).Margin(0, Space5, Space1, 0)
			}
			ui.Column(c).Children(func() {
				for _, row := range group.Rows {
					row()
				}
			})
		}
	})
}

// SettingsRow is a setting: its name and description on the left, the
// control that changes it on the right. The line above the row separates
// it from the one before it.
func SettingsRow(c *ui.Context, p Palette, key, label, description string, control func()) {
	ui.Column(c).Children(func() {
		ui.Box(c).Height(1).Background(p.Hairline)
		ui.Row(c.Key(key)).Padding(Space3, 0).Gap(Space4).AlignItems(ui.Center).MinHeight(44).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, label).FontSize(FontBody).FontWeight(WeightMedium)
				if description != "" {
					ui.Text(c, description).FontSize(FontCaption).TextColor(p.Muted)
				}
			})
			control()
		})
	})
}

// SettingsDivider draws the line between the rows of a group.
func SettingsDivider(c *ui.Context, p Palette) {
	ui.Box(c).Height(1).Background(p.Hairline).Margin(Space3, 0)
}
