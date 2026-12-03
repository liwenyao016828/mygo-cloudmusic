package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"

	"waygu-music/internal/githubdownload"
)

// autoUpdates turns the update plugin on. It is off because this app's
// releases share a repository with the sibling app, whose updater would
// read this app's manifest. Turn it on once it has a release channel of
// its own.
const autoUpdates = false

// The update plugin's check and preferences, which tests swap: they don't
// use the plugin, whose functions panic without it.
var (
	checkForUpdates    = updater.CheckForUpdates
	updateChecks       = updater.AutomaticChecks
	setUpdateChecks    = updater.SetAutomaticChecks
	updateDownloads    = updater.AutomaticDownloads
	setUpdateDownloads = updater.SetAutomaticDownloads
	lastUpdateCheck    = updater.LastCheck
)

// useUpdater checks GitHub's releases for a new version soon after launch
// and then once a day, and offers it in an update window of native UI, in
// Chinese. It must run before App.Run.
func (a *app) useUpdater() {
	mygo.Updater.SetSource(&githubUpdateSource{client: githubdownload.Client(), key: updateKey})
	mygo.Use(native.New(updater.Options{Language: "zh-Hans"}))
	a.updates = true
	// A check or an answer in the update window changes what the settings
	// show.
	updater.OnChange(func() {
		a.syncPluginUpdateChecks()
		if a.settingsWin != nil {
			a.settingsWin.Invalidate()
		}
	})
}
