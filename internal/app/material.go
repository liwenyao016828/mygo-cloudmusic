package app

import (
	"github.com/egoist/mygo"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// Material and SetMaterial expose the global window material to the
// built-in plugin's settings page.
func (h platformHost) Material() string { return h.a.settings.Material }

func (h platformHost) SetMaterial(material string) {
	if !h.canWrite() {
		return
	}
	switch material {
	case "", "glass", "acrylic", "mica", "none":
	default:
		material = ""
	}
	next := h.a.settings
	if next.Material == material {
		return
	}
	next.Material = material
	if err := next.save(); err != nil {
		h.Toast(err.Error())
		return
	}
	h.a.settings = next
	h.a.applyMaterial()
	h.a.redraw()
}

// materialVibrancy maps the listener's global material to the window
// material. The empty string leaves the plugin's own choice alone.
func materialVibrancy(material string) (mygo.Vibrancy, bool) {
	switch material {
	case "glass":
		return mygo.VibrancyGlass, true
	case "acrylic":
		return mygo.VibrancyAcrylic, true
	case "mica":
		return mygo.VibrancyMica, true
	case "none":
		return mygo.VibrancyNone, true
	}
	return "", false
}

// applyMaterial puts the listener's global material on the open windows,
// falling back to the plugin's own material for the default choice.
func (a *app) applyMaterial() {
	if a.platformWindows == nil {
		return
	}
	windows := a.platformWindows[a.platformID]
	material, override := materialVibrancy(a.settings.Material)
	if a.win != nil {
		v := windows[pluginapi.MainWindow].Options.Vibrancy
		if override {
			v = material
		}
		a.win.SetVibrancy(v)
	}
	if a.settingsWin != nil {
		v := windows[pluginapi.SettingsWindow].Options.Vibrancy
		if override {
			v = material
		}
		a.settingsWin.SetVibrancy(v)
	}
}
