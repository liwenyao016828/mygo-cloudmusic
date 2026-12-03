// Package uikit holds the design tokens and the shared building blocks the
// platform views draw with: the spacing, the type scale and the corner
// radii of the interface, and the navigation, page and settings components
// every page is built from.
//
// The tokens follow Codex's design language: a restrained scale of radii
// rather than one soft corner everywhere, small type steps with clear
// hierarchy, and a spacing rhythm of eight.
package uikit

// The spacing rhythm: every gap and padding is a multiple of four.
const (
	Space1 = 4
	Space2 = 8
	Space3 = 12
	Space4 = 16
	Space5 = 20
	Space6 = 24
	Space7 = 32
	Space8 = 40
	Space9 = 48
)

// The corner radii, by what they round: controls are barely rounded, cards
// a little more, and the surfaces that hold a group of content most.
const (
	RadiusControl = 6  // buttons, menu items, selected navigation
	RadiusInput   = 8  // fields and selects
	RadiusCard    = 10 // cards and panels
	RadiusPanel   = 12 // larger surfaces
	RadiusPill    = 999
	RadiusAvatar  = 999 // the round avatar of the account
)

// The type scale: a page title, the headings of the groups within it, the
// text of the rows and the descriptions under them.
const (
	FontTitle    = 28
	FontSubtitle = 22
	FontSection  = 15
	FontGroup    = 12.5
	FontBody     = 13.5
	FontLabel    = 13
	FontCaption  = 12
)

// The weights the interface uses.
const (
	WeightRegular = 400
	WeightMedium  = 500
	WeightSemi    = 600
	WeightBold    = 700
)

// The width of the icon rail and of the navigation sidebar, and the bounds
// they take with the window's size: a narrow window gives them less room,
// a wide one gives them a little more, and neither grows without end.
const (
	RailWidthMin     = 48
	RailWidthMax     = 60
	SidebarWidthMin  = 196
	SidebarWidthMax  = 248
	SidebarRatio     = 0.19
	ContentMaxWidth  = 1080
	SettingsMaxWidth = 920
)

// RailWidth is the width of the icon rail for a window of the given width.
func RailWidth(windowWidth float32) float32 {
	return clamp(windowWidth*0.045, RailWidthMin, RailWidthMax)
}

// SidebarWidth is the width of the navigation sidebar for a window of the
// given width, leaving the content the room it needs.
func SidebarWidth(windowWidth float32) float32 {
	return clamp(windowWidth*SidebarRatio, SidebarWidthMin, SidebarWidthMax)
}

// ContentWidth caps how wide the content of a page grows, so that a wide
// window leaves the reading measure of the text alone.
func ContentWidth(windowWidth float32) float32 {
	return min(windowWidth, ContentMaxWidth)
}

// NarrowWindow reports whether a window is too narrow for the sidebar and
// the content side by side, and the sidebar has to go.
func NarrowWindow(windowWidth float32) bool {
	return windowWidth < 760
}

func clamp(v, low, high float32) float32 {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}
