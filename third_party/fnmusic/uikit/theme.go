package uikit

import (
	"github.com/egoist/mygo/ui"
)

// Palette holds the colors of the interface, resolved for the theme in
// hand: the surfaces, the text, the accents and the lines between.
type Palette struct {
	Dark       bool
	Background ui.Color // the page behind everything
	Sidebar    ui.Color // the sidebar's own surface
	Surface    ui.Color // cards and grouped panels
	Text       ui.Color
	Muted      ui.Color
	Faint      ui.Color
	Hairline   ui.Color
	Hover      ui.Color
	Press      ui.Color
	Accent     ui.Color
	AccentGlow ui.Color
	OnAccent   ui.Color
	CardShade  ui.Color
}

// Theme resolves the palette of a theme, with the accent the listener chose
// and the material the window carries over it.
type Theme struct {
	// Accent is the color the interface highlights with.
	Accent ui.Color
	// Material is the window's material: empty, "glass", "acrylic", "mica"
	// or "none". A material lets the system's own backdrop show through the
	// page and the panels over it.
	Material string
}

// Palette resolves the colors for a theme.
func (t Theme) Palette(base *ui.Theme) Palette {
	accent := t.Accent
	if accent.A == 0 {
	accent = base.Accent
	}
	if accent.A == 0 {
		accent = ui.Oklch(0.67, 0.16, 150)
	}
	onAccent := OnAccentColor(accent)
	glow := accent.Mix(ui.RGB(255, 255, 255), 0.4)
	if base.Dark {
		glow = accent.Mix(ui.RGB(255, 255, 255), 0.16)
	}
	p := Palette{
		Dark:       base.Dark,
		Accent:     accent,
		AccentGlow: glow,
		OnAccent:   onAccent,
	}
	if base.Dark {
		p.Background = ui.Hex("#1b1b1d")
		p.Sidebar = ui.Hex("#1f1f22")
		p.Surface = ui.Hex("#232326")
		p.Text = ui.Hex("#eeeeef")
		p.Muted = ui.RGBA(235, 235, 240, 0.56)
		p.Faint = ui.RGBA(235, 235, 240, 0.32)
		p.Hairline = ui.RGBA(255, 255, 255, 0.08)
		p.Hover = ui.RGBA(255, 255, 255, 0.06)
		p.Press = ui.RGBA(255, 255, 255, 0.1)
		p.CardShade = ui.RGBA(0, 0, 0, 0.45)
	} else {
		p.Background = ui.Hex("#ffffff")
		p.Sidebar = ui.Hex("#f8f8f8")
		p.Surface = ui.Hex("#ffffff")
		p.Text = ui.Hex("#1b1b1b")
		p.Muted = ui.RGBA(20, 20, 22, 0.56)
		p.Faint = ui.RGBA(20, 20, 22, 0.34)
		p.Hairline = ui.RGBA(0, 0, 0, 0.08)
		p.Hover = ui.RGBA(0, 0, 0, 0.05)
		p.Press = ui.RGBA(0, 0, 0, 0.085)
		p.CardShade = ui.RGBA(0, 0, 0, 0.12)
	}
	return p
}

// MaterialTint is the color a panel takes over the window's material: white
// over a light window, black over a dark one, so that the text on it reads.
func MaterialTint(dark bool, material string) ui.Color {
	switch material {
	case "glass":
		if dark {
			return ui.RGBA(0, 0, 0, 0.2)
		}
		return ui.RGBA(255, 255, 255, 0.18)
	case "acrylic":
		if dark {
			return ui.RGBA(0, 0, 0, 0.24)
		}
		return ui.RGBA(255, 255, 255, 0.24)
	case "mica":
		if dark {
			return ui.RGBA(0, 0, 0, 0.32)
		}
		return ui.RGBA(255, 255, 255, 0.32)
	}
	return ui.Transparent
}

// OnAccentColor is text over the accent: dark where the accent is light,
// white where it is dark, so any choice keeps its contrast.
func OnAccentColor(accent ui.Color) ui.Color {
	lum := 0.2126*float64(accent.R)/255 + 0.7152*float64(accent.G)/255 + 0.0722*float64(accent.B)/255
	if lum > 0.55 {
		return ui.Hex("#101012")
	}
	return ui.RGB(255, 255, 255)
}
