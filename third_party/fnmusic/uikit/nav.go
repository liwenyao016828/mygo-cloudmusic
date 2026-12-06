package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// IconSize is the size of the icons in the navigation: one size for the
// rail, another for the sidebar, so that the rail's stays legible without
// the sidebar's crowding its label.
const (
	RailIconSize    = 19
	SidebarIconSize = 16
)

// NavItem is a row of the navigation sidebar: an icon, a label, and the
// state that says it is where the user is.
type NavItem struct {
	Icon     *ui.SVG
	Label    string
	Selected bool
	OnClick  func()
}

// NavGroup is a group of the sidebar's items, under a heading.
type NavGroup struct {
	Title string
	Items []NavItem
}

// RailButton is one icon of the rail.
func RailButton(c *ui.Context, p Palette, item NavItem) {
	color := p.Muted
	if item.Selected {
		color = p.Text
	}
	b := ui.ButtonBase(c.Key("uikit-rail-"+item.Label)).Size(36, 36).Radius(RadiusControl).
		Center().FocusRing(false).Label(item.Label)
	bg := ui.Transparent
	if item.Selected {
		bg = p.Press
	} else if b.Hovered() {
		bg = p.Hover
	}
	b.Background(bg)
	b.Children(func() {
		ui.Icon(c, item.Icon).Size(RailIconSize, RailIconSize).TextColor(color)
	})
	b.Tooltip(item.Label)
	if item.OnClick != nil && b.Clicked() {
		item.OnClick()
	}
}

// Sidebar draws the navigation sidebar: its groups, and the items of each.
func Sidebar(c *ui.Context, p Palette, groups []NavGroup) {
	ui.Column(c.Key("uikit-sidebar")).PaddingX(Space3).Gap(8).Children(func() {
		for _, group := range groups {
			if group.Title != "" {
				ui.Text(c, group.Title).FontSize(FontGroup).FontWeight(WeightSemi).
					TextColor(p.Faint).Margin(Space3, Space2, Space3, Space2)
			}
			for _, item := range group.Items {
				NavRow(c, p, item)
			}
		}
	})
}

// NavRow is one item of the sidebar.
func NavRow(c *ui.Context, p Palette, item NavItem) {
	b := ui.ButtonBase(c.Key("uikit-nav-" + item.Label)).Height(34).PaddingX(Space2).Gap(Space2).
		Radius(RadiusControl).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(item.Label)
	bg := ui.Transparent
	if item.Selected {
		bg = p.Press
	} else if b.Hovered() {
		bg = p.Hover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	color := p.Text
	if item.Selected {
		color = p.Text
	}
	b.Children(func() {
		ui.Icon(c, item.Icon).Size(SidebarIconSize, SidebarIconSize).TextColor(color)
		ui.Text(c, item.Label).FontSize(FontBody).FontWeight(WeightMedium).
			TextColor(color).SingleLine().Shrink(1).MinWidth(0)
	})
	if item.OnClick != nil && b.Clicked() {
		item.OnClick()
	}
}

// IconButton is a round button of an icon alone, as the navigation and the
// page headers use.
func IconButton(c *ui.Context, p Palette, icon *ui.SVG, size float32, color ui.Color, label string) ui.Element {
	b := ui.ButtonBase(c.Key("uikit-icon-"+label)).Size(size+Space3, size+Space3).Center().
		Radius(RadiusControl).FocusRing(false).Label(label).TextColor(color)
	bg := ui.Transparent
	if b.Hovered() {
		bg = p.Hover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	pose := ui.Pose{}
	if b.Pressed() {
		pose.Scale = 0.92
	}
	b.AnimatePose(pose, ui.Snappy)
	b.Children(func() {
		ui.Icon(c, icon).Size(size, size)
	})
	return b
}
