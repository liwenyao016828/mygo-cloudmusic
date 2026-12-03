package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

func loginShortcutPath() (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "AppData", "Roaming", "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "音乐.lnk"), nil
}

// loginShortcutPathFunc finds the login shortcut. Tests replace it so they
// never touch the listener's real Startup folder.
var loginShortcutPathFunc = loginShortcutPath

func setWindowsLoginShortcut(enabled bool, install func() (string, error)) error {
	if !enabled {
		path, err := install()
		if err != nil {
			return err
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	path, err := install()
	if err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	workDir := filepath.Dir(executable)
	quoted := func(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
	script := fmt.Sprintf(`$s = (New-Object -ComObject WScript.Shell).CreateShortcut(%s); $s.TargetPath = %s; $s.WorkingDirectory = %s; $s.Save()`,
		quoted(path), quoted(executable), quoted(workDir))
	command := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return command.Run()
}

func syncLoginShortcut(enabled bool) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	if err := setWindowsLoginShortcut(enabled, loginShortcutPathFunc); err != nil {
		log.Printf("startup shortcut: %v", err)
		return err
	}
	return nil
}

func (a *app) applyTrayPreferences(launchAtLogin, autoPlayOnStart bool) {
	next := a.settings
	next.LaunchAtLogin = launchAtLogin
	next.AutoPlayOnStart = autoPlayOnStart
	if err := next.save(); err != nil {
		log.Printf("startup preferences: %v", err)
		a.toast = "保存设置失败：" + err.Error()
		a.redraw()
		return
	}
	// The switch row has already written the new value into a.settings
	// before this runs, so the old value can't be compared: syncing is
	// idempotent, so always bring the shortcut in line with the choice.
	if err := syncLoginShortcut(launchAtLogin); err != nil {
		a.toast = "开机启动设置失败：" + err.Error()
	}
	a.settings = next
	if a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
	}
	a.redraw()
}

var startupRestore struct{ active bool }

func (a *app) finishStartupRestore() {
	if !startupRestore.active {
		return
	}
	startupRestore.active = false
	if a.settings.AutoPlayOnStart && a.pl != nil && a.pl.Current() != nil && !a.pl.Playing() {
		a.pl.Start()
	}
}

// hostSettingsSection shows the host's own settings above the plugin's.
func (a *app) hostSettingsSection(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(24, 28, 0, 28).Gap(8).Children(func() {
		ui.Text(c, "通用").FontSize(12).FontWeight(600).TextColor(t.TextMuted).Margin(0, 4, 4, 4)
		ui.Column(c.Key("host-general")).FillWidth().Radius(12).Background(t.Background).Border(1, t.Border).
			Dividers(1, t.Border).Children(func() {
			hostSwitchRow(c, "host-launch-at-login", "开机启动", "登录 Windows 时自动打开音乐", &a.settings.LaunchAtLogin, func() {
				a.applyTrayPreferences(a.settings.LaunchAtLogin, a.settings.AutoPlayOnStart)
			})
			hostSwitchRow(c, "host-auto-play", "启动后播放音乐", "打开音乐时，从上次暂停的位置继续播放", &a.settings.AutoPlayOnStart, func() {
				a.applyTrayPreferences(a.settings.LaunchAtLogin, a.settings.AutoPlayOnStart)
			})
		})
	})
}

func hostSwitchRow(c *ui.Context, key, label, desc string, on *bool, changed func()) {
	ui.Row(c.Key(key)).Padding(12, 16).Gap(16).AlignItems(ui.Center).MinHeight(48).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).FontWeight(500)
			ui.Text(c, desc).FontSize(12).TextColor(c.Theme().TextMuted)
		})
		if ui.Switch(c.Key(key+"-switch"), on).Label(label + "开关").Changed() {
			changed()
		}
	})
}
