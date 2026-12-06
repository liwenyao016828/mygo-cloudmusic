//go:build !windows

package app

func platformLoginShortcut(bool) error                           { return nil }
func setWindowsLoginShortcut(bool, func() (string, error)) error { return nil }
