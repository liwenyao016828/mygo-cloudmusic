package app

import (
	"testing"

	"github.com/egoist/mygo"
)

// The global material choices map to the window materials, and an unknown
// value leaves the plugin's own material alone.
func TestMaterialVibrancy(t *testing.T) {
	for material, want := range map[string]mygo.Vibrancy{
		"glass":   mygo.VibrancyGlass,
		"acrylic": mygo.VibrancyAcrylic,
		"mica":    mygo.VibrancyMica,
		"none":    mygo.VibrancyNone,
	} {
		got, ok := materialVibrancy(material)
		if !ok || got != want {
			t.Errorf("materialVibrancy(%q) = %q, %v; want %q, true", material, got, ok, want)
		}
	}
	for _, material := range []string{"", "follow", "bogus"} {
		if got, ok := materialVibrancy(material); ok {
			t.Errorf("materialVibrancy(%q) = %q, true; want no override", material, got)
		}
	}
}
