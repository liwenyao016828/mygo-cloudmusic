package fnmusic

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
)

const appName = "音乐"

// Start creates the Feiniu instance and registers its native windows.
func Start(start pluginapi.Startup) pluginapi.Adapter {
	preferences, save := pluginapi.BindSettings(start.Settings, platformPreferences{})
	adapter := NewAdapter(start.Host, preferences, save)
	adapter.home.settings = start.Host.Presentation()
	adapter.home.npPane = adapter.home.lyricsPaneChosen()
	if prefs, ok := start.Host.(appPreferences); ok {
		_, _, minutes, mode, pane, last := prefs.AppPreferences()
		adapter.home.lastNowPlayingPane = last
		if last != "" {
			adapter.home.npPane = paneIndex(last)
		}
		if minutes > 0 {
			if mode == "fixed" {
				adapter.home.npPane = paneIndex(pane)
			} else if last != "" {
				adapter.home.npPane = paneIndex(last)
			}
		}
	}
	var continuity pluginapi.PlaybackContinuity
	start.RegisterLifecycle(pluginapi.Lifecycle{
		Activate: func(ctx context.Context, c pluginapi.PlaybackContinuity) {
			adapter.home.scope = ctx
			adapter.state.activate(ctx)
			adapter.home.ResetNavigation(Route{Page: PageLibrary})
			continuity = c
		},
		Ready: func(event pluginapi.Activation) {
			if event.Main != nil {
				adapter.home.fullscreen.bind(event.Main, adapter.home.host.Invalidate)
			}
			adapter.connectOnActivation(event)
			restoreStartupSession(adapter, event, continuity)
		},
		Deactivate: func(switching bool) {
			adapter.home.CloseTransient()
			if switching {
				_ = adapter.runtime.Cancel(context.Background())
			}
		},
	})
	start.RegisterWindow(pluginapi.MainWindow, pluginapi.Window{
		Options: mygo.WindowOptions{
			Title:                appName,
			Width:                1180,
			Height:               780,
			MinWidth:             880,
			MinHeight:            580,
			StateKey:             "main",
			TitleBarStyle:        mygo.TitleBarHidden,
			TitleBarHeight:       buttonsHeight,
			TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
			Vibrancy:             mygo.VibrancySidebar,
			BackgroundColor:      "light-dark(#ffffff, #141416)",
		},
		Root: adapter.home.mainWindow,
	})
	start.RegisterWindow(pluginapi.SettingsWindow, pluginapi.Window{
		Options: mygo.WindowOptions{
			Title:           "设置",
			Width:           560,
			Height:          720,
			MinWidth:        480,
			MinHeight:       420,
			StateKey:        "settings",
			DisableMaximize: true,
			DisableMinimize: true,
			AutoHideMenuBar: true,
			BackgroundColor: "light-dark(#f4f4f6, #1c1c1f)",
		},
		Root: adapter.home.mainWindow,
	})
	start.RegisterMenu(pluginapi.ApplicationMenu, adapter.home.applicationMenu)
	start.RegisterMenu(pluginapi.TrayMenu, adapter.home.trayMenu)
	start.RegisterWindow(pluginapi.DesktopLyricsWindow, pluginapi.Window{
		Options: mygo.WindowOptions{
			Title: "桌面歌词", Width: desktopLyricsWidth, Height: desktopLyricsHeight,
			Hidden: true, Frameless: true, Transparent: true, BackgroundColor: "#00000000",
			Vibrancy: mygo.VibrancyGlassClear, AlwaysOnTop: true, SkipTaskbar: true,
			DisableShadow: true, DisableResize: true, DisableMinimize: true, DisableMaximize: true,
		},
		Root: adapter.home.desktopLyricsView,
	})
	if start.MenuBarPanel != nil {
		start.RegisterWindow(pluginapi.QuickPlayerWindow, adapter.home.quickPlayer(start.MenuBarPanel))
	}
	return adapter
}

func (h *Home) settingsWindow(c *ui.Context) {
	h.openSettingsPage()
	h.mainWindow(c)
}

// restoreStartupSession brings back the queue left at shutdown once the
// cold-start connection can play it, so automatic playback is not lost to
// the first stream resolve racing the sign-in.
func restoreStartupSession(adapter *Adapter, event pluginapi.Activation, continuity pluginapi.PlaybackContinuity) {
	if !event.ColdStart || continuity == nil {
		return
	}
	restore := func() {
		if event.Context.Err() != nil {
			return
		}
		if session, ok := continuity.LoadSession(); ok {
			continuity.Restore(session)
		}
	}
	if !adapter.runtime.Configured() || adapter.state.Connected() {
		restore()
		return
	}
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		timeout := time.NewTimer(20 * time.Second)
		defer timeout.Stop()
		for {
			select {
			case <-event.Context.Done():
				return
			case <-timeout.C:
				adapter.home.host.Post(restore)
				return
			case <-ticker.C:
				if adapter.state.Connected() {
					adapter.home.host.Post(restore)
					return
				}
			}
		}
	}()
}
