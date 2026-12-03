package app

import (
	"encoding/json"
	"testing"
)

// Inheriting the sibling app's settings keeps its choices, but not its login
// shortcut, and keeps this app's own window material.
func TestMergeInheritedSettings(t *testing.T) {
	current := []byte(`{"material":"acrylic","appearance":"light"}`)
	old := []byte(`{"appearance":"dark","platform":"fnmusic","launchAtLogin":true,"material":"glass","autoPlayOnStart":true}`)
	var got map[string]any
	if err := json.Unmarshal(mergeInheritedSettings(current, old), &got); err != nil {
		t.Fatal(err)
	}
	if got["appearance"] != "dark" || got["platform"] != "fnmusic" || got["autoPlayOnStart"] != true {
		t.Errorf("the sibling's choices were not inherited: %v", got)
	}
	if got["material"] != "acrylic" {
		t.Errorf("the material was overwritten: %v", got["material"])
	}
	if _, ok := got["launchAtLogin"]; ok {
		t.Error("the sibling's login shortcut setting was carried over")
	}
	if string(mergeInheritedSettings(current, []byte("not json"))) != string(current) {
		t.Error("unreadable settings changed the current ones")
	}
}
