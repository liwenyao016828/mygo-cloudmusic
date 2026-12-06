package app

import (
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func platformLoginShortcut(enabled bool) error {
	return setWindowsLoginShortcut(enabled, func() (string, error) {
		dir, err := windows.KnownFolderPath(windows.FOLDERID_Startup, windows.KF_FLAG_DEFAULT)
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, appName+".lnk"), nil
	})
}

func setWindowsLoginShortcut(enabled bool, location func() (string, error)) error {
	path, err := location()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	status, _, _ := shortcutOle32.NewProc("CoInitializeEx").Call(0, 2)
	if uint32(status) != 0x80010106 {
		if err := shortcutHRESULT(status); err != nil {
			return err
		}
		defer shortcutOle32.NewProc("CoUninitialize").Call()
	}
	link, err := newShellLink()
	if err != nil {
		return err
	}
	defer link.call(2)
	for _, value := range []struct {
		method int
		text   string
	}{{20, executable}, {9, filepath.Dir(executable)}} {
		text, err := windows.UTF16PtrFromString(value.text)
		if err != nil {
			return err
		}
		if err := shortcutHRESULT(link.call(value.method, uintptr(unsafe.Pointer(text)))); err != nil {
			return err
		}
	}
	persist, err := shellLinkPersistence(link)
	if err != nil {
		return err
	}
	defer persist.call(2)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return shortcutHRESULT(persist.call(6, uintptr(unsafe.Pointer(name)), 1))
}
