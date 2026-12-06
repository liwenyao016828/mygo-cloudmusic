package app

import (
	"fmt"
	"log"

	"github.com/egoist/mygo/ui"
)

var updateLoginShortcut = platformLoginShortcut

func (a *app) applyTrayPreferences(launchAtLogin, autoPlayOnStart bool) {
	next := a.settings
	next.LaunchAtLogin = launchAtLogin
	next.AutoPlayOnStart = autoPlayOnStart
	if err := a.saveAppPreferences(next); err != nil {
		a.toast = err.Error()
		a.redraw()
		return
	}
}

func (a *app) saveAppPreferences(next settings) error {
	launchChanged := next.LaunchAtLogin != a.settings.LaunchAtLogin
	if launchChanged {
		if err := updateLoginShortcut(next.LaunchAtLogin); err != nil {
			return fmt.Errorf("无法更新开机启动：%w", err)
		}
	}
	if err := next.save(); err != nil {
		if launchChanged {
			if rollback := updateLoginShortcut(a.settings.LaunchAtLogin); rollback != nil {
				log.Printf("restore login shortcut: %v", rollback)
			}
		}
		return fmt.Errorf("无法保存设置：%w", err)
	}
	a.settings = next
	if a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
	}
	a.redraw()
	return nil
}

func (a *app) finishStartupRestore() {
	if !a.startupRestore {
		return
	}
	a.startupRestore = false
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
			hostSwitchRow(c, "host-launch-at-login", "开机启动", "登录 Windows 时自动打开肥牛音乐", a.settings.LaunchAtLogin, func(enabled bool) {
				a.applyTrayPreferences(enabled, a.settings.AutoPlayOnStart)
			})
			hostSwitchRow(c, "host-auto-play", "启动后播放音乐", "打开肥牛音乐时，从上次暂停的位置继续播放", a.settings.AutoPlayOnStart, func(enabled bool) {
				a.applyTrayPreferences(a.settings.LaunchAtLogin, enabled)
			})
		})
	})
}

func hostSwitchRow(c *ui.Context, key, label, desc string, on bool, changed func(bool)) {
	ui.Row(c.Key(key)).Padding(12, 16).Gap(16).AlignItems(ui.Center).MinHeight(48).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).FontWeight(500)
			ui.Text(c, desc).FontSize(12).TextColor(c.Theme().TextMuted)
		})
		if ui.Switch(c.Key(key+"-switch"), &on).Label(label + "开关").Changed() {
			changed(on)
		}
	})
}
