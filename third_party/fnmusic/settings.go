package fnmusic

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/fnmusic/uikit"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

type appPreferences interface {
	AppPreferences() (bool, bool, int, string, string, string)
	SetAppPreferences(bool, bool, int, string, string, string)
	RememberNowPlayingPane(string)
}

// settingsCategories are the sections of the settings, in the order the
// settings page shows them.
var settingsCategories = []string{"通用", "飞牛音乐", "外观", "音频", "歌词", "缓存", "关于"}

func (h *Home) Settings(c *ui.Context) {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	t := *c.Theme()
	width, _ := c.Size()
	available := width - h.sideWidth()
	pad := max(float32(32), (available-uikit.SettingsMaxWidth)/2)
	top, bottom := h.insets(c)
	// The title and cards scroll under the header, so the header needs its
	// frosted edge over them just as a track list does.
	h.underTop = true
	category := h.settingsCategory
	if category == "" {
		category = "通用"
	}
	ui.Row(c.Key("settings-layout")).Fill().Padding(top+12, 0, bottom+12, 0).Children(func() {
		ui.Scroll(c.Key("settings-page")).Grow(1).FillHeight().
			Padding(uikit.Space6, max(float32(36), pad), uikit.Space6, max(float32(36), pad)).Children(func() {
			ui.Box(c).MaxWidth(uikit.SettingsMaxWidth).Children(func() {
				if h.sidebarMode == "hidden" {
					h.settingsInlineNavigation(c, category, t)
				}
				h.heading(c, category, "")
				if category == "通用" {
					if prefs, ok := h.host.(appPreferences); ok {
						settingsCard(c, "启动与播放", func() {
							launch, autoplay, minutes, mode, pane, last := prefs.AppPreferences()
							appPreferenceSwitch(c, "host-launch-at-login", "开机启动", "登录 Windows 时自动打开音乐", &launch, func() {
								prefs.SetAppPreferences(launch, autoplay, minutes, mode, pane, last)
							})
							appPreferenceSwitch(c, "host-auto-play", "启动后播放音乐", "打开音乐时，从上次暂停的位置继续播放", &autoplay, func() {
								prefs.SetAppPreferences(launch, autoplay, minutes, mode, pane, last)
							})
							ui.Row(c).Padding(14, 16).Gap(16).AlignItems(ui.Center).Children(func() {
								ui.Column(c).Grow(1).Gap(3).Children(func() {
									ui.Text(c, "自动展开播放页面").FontSize(13.5).FontWeight(500)
									ui.Text(c, "连续播放指定时间后打开播放详情；0 表示关闭").FontSize(12).TextColor(t.TextMuted)
								})
								labels := []string{"关闭", "1 分钟", "3 分钟", "5 分钟", "10 分钟", "15 分钟", "30 分钟"}
								chosen := "关闭"
								minutesLabels := map[int]string{0: "关闭", 1: "1 分钟", 3: "3 分钟", 5: "5 分钟", 10: "10 分钟", 15: "15 分钟", 30: "30 分钟"}
								if label, ok := minutesLabels[minutes]; ok {
									chosen = label
								}
								if ui.Select(c.Key("auto-expand-minutes"), &chosen, labels).Label("自动展开时间").Width(150).Changed() {
									values := map[string]int{"关闭": 0, "1 分钟": 1, "3 分钟": 3, "5 分钟": 5, "10 分钟": 10, "15 分钟": 15, "30 分钟": 30}
									prefs.SetAppPreferences(launch, autoplay, values[chosen], mode, pane, last)
								}
							})
							ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).Children(func() {
								ui.Column(c).Grow(1).Gap(3).Children(func() {
									ui.Text(c, "展开时显示").FontSize(13.5).FontWeight(500)
									ui.Text(c, "跟随上次使用，或固定打开一个面板").FontSize(12).TextColor(t.TextMuted)
								})
								modes := []string{"跟随上次", "固定面板"}
								modeLabel := modes[0]
								if mode == "fixed" {
									modeLabel = modes[1]
								}
								if ui.Select(c.Key("auto-expand-mode"), &modeLabel, modes).Label("展开面板模式").Width(150).Changed() {
									mode = "last"
									if modeLabel == modes[1] {
										mode = "fixed"
									}
									prefs.SetAppPreferences(launch, autoplay, minutes, mode, pane, last)
								}
							})
							if mode == "fixed" {
								ui.Row(c).Padding(14, 16).Gap(16).AlignItems(ui.Center).Children(func() {
									ui.Text(c, "固定展开面板").FontSize(13.5).FontWeight(500).Grow(1)
									panes := []string{"歌词", "律动", "待播清单", "选歌"}
									paneLabel := paneDisplay(pane)
									if ui.Select(c.Key("auto-expand-pane"), &paneLabel, panes).Label("固定展开面板").Width(150).Changed() {
										prefs.SetAppPreferences(launch, autoplay, minutes, mode, paneValue(paneLabel), last)
									}
								})
							}
						})
					}
				}
				if category == "飞牛音乐" {
					settingsCard(c, "飞牛音乐", func() {
						var cfg connectionConfig
						if h.runtime != nil {
							cfg = h.runtime.Config()
						}
						ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Grow(1).Gap(3).Children(func() {
								name := "未连接"
								desc := "连接后可播放飞牛音乐库、歌单和喜欢的歌曲"
								if h.state.Connected() {
									name = cfg.Username
									if name == "" {
										name = "飞牛音乐"
									}
									desc = "已连接 · " + displayAddress(cfg)
								}
								if err := h.state.Error(); err != nil {
									desc = "连接失败：" + err.Error()
								}
								ui.Text(c, name).FontSize(13.5).FontWeight(500)
								ui.Text(c, desc).FontSize(12).TextColor(t.TextMuted)
							})
							label := "连接…"
							if h.state.Connected() {
								label = "重新连接…"
							}
							if actionPill(c, "fnmusic-connection-open", iconServer, label, true).Clicked() {
								h.openConnection()
							}
							if h.state.Connected() && actionPill(c, "fnmusic-disconnect", iconSignOut, "断开", false).Clicked() {
								h.disconnect()
							}
						})
						if h.state.Connected() {
							h.transcodeSettings(c, t)
						}
						h.replayGainSettings(c, t)
					})
				}
				if category == "外观" {
					settingsCard(c, "界面布局", func() {
						ui.Row(c).Padding(14, 16).Gap(16).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Grow(1).Gap(3).Children(func() {
								ui.Text(c, "侧边栏显示").FontSize(13.5).FontWeight(500)
								ui.Text(c, "折叠仅收起一级音乐导航，设置分类保持展开").FontSize(12).TextColor(t.TextMuted)
							})
							mode := 0
							if h.sidebarMode == "collapse" {
								mode = 1
							} else if h.sidebarMode == "hidden" {
								mode = 2
							}
							ui.Segmented(c.Key("fnmusic-sidebar-mode"), &mode, "展开", "折叠", "隐藏").Label("侧边栏显示").
								OnChange(func() { h.setSidebarMode([]string{"", "collapse", "hidden"}[mode]) })
						})
						h.themeColorSettings(c, t)
					})
				}
				h.desktopSettings(c)
			})
		})
	})
	h.connectionDialog(c)
}

func (h *Home) settingsInlineNavigation(c *ui.Context, category string, t ui.Theme) {
	p := paletteFor(&t)
	ui.Row(c.Key("settings-inline-navigation")).Gap(uikit.Space1).Margin(0, 0, uikit.Space5, 0).Children(func() {
		for _, name := range settingsCategories {
			name := name
			button := ui.ButtonBase(c.Key("settings-inline-" + name)).Height(30).PaddingX(10).
				Radius(uikit.RadiusControl).FocusRing(false).Label(name)
			bg := ui.Transparent
			if category == name {
				bg = p.press
			} else if button.Hovered() {
				bg = p.hover
			}
			button.Background(bg).Children(func() {
				ui.Text(c, name).FontSize(uikit.FontBody).FontWeight(uikit.WeightMedium)
			})
			if button.Clicked() {
				h.settingsCategory = name
				h.host.Invalidate()
			}
		}
	})
}

func settingsCard(c *ui.Context, title string, rows func()) {
	p := paletteFor(c.Theme())
	ui.Column(c.Key(title)).Children(func() {
		ui.Text(c, title).FontSize(uikit.FontCaption).FontWeight(uikit.WeightSemi).
			TextColor(p.muted).Margin(0, uikit.Space5, uikit.Space1, 0)
		ui.Column(c).Children(func() {
			rows()
		})
	})
}

func appPreferenceSwitch(c *ui.Context, key, label, description string, value *bool, changed func()) {
	uikit.SettingsRow(c, uikit.Theme{}.Palette(c.Theme()), key, label, description, func() {
		if ui.Switch(c.Key(key+"-switch"), value).Label(label + "开关").Changed() {
			changed()
		}
	})
}

func paneDisplay(pane string) string {
	switch pane {
	case "rhythm":
		return "律动"
	case "queue":
		return "待播清单"
	case "selection":
		return "选歌"
	default:
		return "歌词"
	}
}

func paneValue(label string) string {
	switch label {
	case "律动":
		return "rhythm"
	case "待播清单":
		return "queue"
	case "选歌":
		return "selection"
	default:
		return "lyrics"
	}
}

// themeColorSettings lets the listener pick the accent from the palette.
func (h *Home) themeColorSettings(c *ui.Context, t ui.Theme) {
	ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, "主题色").FontSize(13.5).FontWeight(500)
			ui.Text(c, "选择界面强调色，影响按钮、选中项和高光").FontSize(12).TextColor(t.TextMuted)
		})
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			for _, color := range themeColors {
				key := c.Key("fnmusic-theme-" + color.id)
				swatch := ui.ButtonBase(key).Size(24, 24).Radius(999).FocusRing(false).Label("主题色 " + color.name)
				swatch.Background(color.light)
				if color.id == h.themeColor {
					swatch.Border(2, t.Text)
				} else if swatch.Hovered() {
					swatch.Border(1, t.Border)
				}
				if swatch.Clicked() {
					h.runtime.SetThemeColor(color.id)
					h.themeColor = color.id
					h.host.Invalidate()
				}
			}
		})
	})
	ui.Row(c).Padding(12, 16).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "自定义 HEX").FontSize(13).Width(110)
		in := ui.TextInput(c.Key("fnmusic-theme-hex"), &h.customThemeColor).Placeholder("#RRGGBB").Label("自定义主题色 HEX").FontSize(13)
		if in.Submitted() {
			h.applyCustomThemeColor()
		}
		if ui.Button(c, "应用").Clicked() {
			h.applyCustomThemeColor()
		}
		if h.themeColorError != "" {
			ui.Text(c, h.themeColorError).FontSize(12).TextColor(t.Danger)
		}
	})
}

func normalizedThemeColor(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if len(value) != 7 || value[0] != '#' {
		return "", false
	}
	for _, ch := range value[1:] {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F') {
			return "", false
		}
	}
	return strings.ToUpper(value), true
}

func (h *Home) applyCustomThemeColor() {
	color, ok := normalizedThemeColor(h.customThemeColor)
	if !ok {
		h.themeColorError = "请输入有效的 #RRGGBB 颜色"
		return
	}
	h.themeColorError = ""
	h.themeColor = color
	h.runtime.SetThemeColor(color)
	h.host.Invalidate()
}

func (h *Home) transcodeSettings(c *ui.Context, t ui.Theme) {
	if h.runtime == nil {
		return
	}
	transcode := h.runtime.Transcode()
	mode, bitrate := transcode.Mode, transcode.Bitrate
	ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, "转码策略").FontSize(13.5).FontWeight(500)
			ui.Text(c, "自动模式只转换播放器不支持的格式").FontSize(12).TextColor(t.TextMuted)
		})
		labels := []string{"自动转码", "仅原始格式", "始终转码"}
		chosen := labels[0]
		if mode == transcodeNative {
			chosen = labels[1]
		} else if mode == transcodeAlways {
			chosen = labels[2]
		}
		if ui.Select(c.Key("fnmusic-transcode-mode"), &chosen, labels).Label("转码策略").Width(150).Changed() {
			m := transcodeAuto
			if chosen == labels[1] {
				m = transcodeNative
			} else if chosen == labels[2] {
				m = transcodeAlways
			}
			h.runtime.SetTranscode(transcodeSettings{Mode: m, Bitrate: bitrate})
		}
	})
	ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, "转码码率").FontSize(13.5).FontWeight(500)
			ui.Text(c, "仅服务端转码时生效").FontSize(12).TextColor(t.TextMuted)
		})
		values := h.runtime.TranscodeBitrates()
		labels := make([]string, len(values))
		chosen := "自动"
		for i, v := range values {
			labels[i] = "自动"
			if v > 0 {
				labels[i] = fmt.Sprintf("%d kbps", v)
			}
			if v == bitrate {
				chosen = labels[i]
			}
		}
		if ui.Select(c.Key("fnmusic-transcode-bitrate"), &chosen, labels).Label("转码码率").Width(150).Disabled(mode == transcodeNative).Changed() {
			for i, label := range labels {
				if label == chosen {
					h.runtime.SetTranscode(transcodeSettings{Mode: mode, Bitrate: values[i]})
					break
				}
			}
		}
	})
}

// replayGainSettings changes the playback engine's album ReplayGain mode.
func (h *Home) replayGainSettings(c *ui.Context, t ui.Theme) {
	if h.runtime == nil {
		return
	}
	enabled := h.runtime.AudioPreferences().ReplayGainMode == "album"
	ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, "音量均衡").FontSize(13.5).FontWeight(500)
			ui.Text(c, "MPV 按专辑 ReplayGain 标签调整音量；转码或缺少标签时可能无效").FontSize(12).TextColor(t.TextMuted)
		})
		ui.Switch(c.Key("fnmusic-replay-gain"), &enabled).Label("启用音量均衡").OnClick(func() {
			h.runtime.SetReplayGain(enabled)
			if host, ok := h.host.(pluginapi.AudioPreferenceServices); ok {
				host.AudioPreferencesChanged(h.runtime.AudioPreferences())
			}
		})
	})
}
