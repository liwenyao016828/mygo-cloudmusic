//go:build windows

package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

func ensureTrayIconVisible() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	exe = filepath.Clean(exe)
	for attempt := 0; attempt < 20; attempt++ {
		if promoteTrayIcon(exe) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func promoteTrayIcon(exe string) bool {
	root, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\NotifyIconSettings`, registry.READ)
	if err != nil {
		return false
	}
	defer root.Close()
	names, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return false
	}
	for _, name := range names {
		key, err := registry.OpenKey(root, name, registry.READ|registry.WRITE)
		if err != nil {
			continue
		}
		path, _, pathErr := key.GetStringValue("ExecutablePath")
		if pathErr == nil && strings.EqualFold(filepath.Clean(path), exe) {
			_, _, stateErr := key.GetIntegerValue("IsPromoted")
			if stateErr == registry.ErrNotExist {
				_ = key.SetDWordValue("IsPromoted", 1)
			}
			key.Close()
			return true
		}
		key.Close()
	}
	return false
}
