package uikit

import (
	"github.com/egoist/mygo/ui"
)

// Page is the container every page's content sits in: the room it leaves
// around the content, and the width the content grows to.
type Page struct {
	// Top and Bottom are the room above and below the content, for the
	// window's own bars.
	Top, Bottom float32
	// MaxWidth caps the width of the content; zero leaves it to the window.
	MaxWidth float32
	// Tight asks for a little less room at the sides, as the lists of
	// tracks and cards want more of the width.
	Tight bool
}

// SidePadding is the room the content leaves at the left and the right.
func (p Page) SidePadding() float32 {
	if p.Tight {
		return Space7
	}
	return Space8
}

// Header draws a page's title, with the description under it.
func Header(c *ui.Context, p Palette, title, sub string) {
	ui.Column(c).Gap(Space1).Margin(0, 0, Space5, 0).Children(func() {
		if sub != "" {
			ui.Text(c, sub).FontSize(FontCaption).FontWeight(WeightSemi).
				TextColor(p.Muted).LetterSpacing(0.3)
		}
		ui.Text(c, title).FontSize(FontTitle).FontWeight(WeightBold).LetterSpacing(-0.5)
	})
}

// Section draws the title of a group of content within a page.
func Section(c *ui.Context, p Palette, title string) ui.Element {
	return ui.Text(c, title).FontSize(FontSection).FontWeight(WeightSemi).
		Margin(Space7, 0, Space3, 0)
}

// GroupTitle draws the small heading of a group within a page.
func GroupTitle(c *ui.Context, p Palette, title string) ui.Element {
	return ui.Text(c, title).FontSize(FontGroup).FontWeight(WeightSemi).
		TextColor(p.Muted).Margin(0, Space2, Space1, Space2)
}
