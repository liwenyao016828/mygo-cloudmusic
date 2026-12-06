package fnmusic

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type playbackTimer struct {
	trackID int64
	elapsed time.Duration
	opened  bool
	lastAt  time.Time
}

func (timer *playbackTimer) advance(trackID int64, elapsed time.Duration, playing bool, threshold time.Duration) bool {
	if trackID != timer.trackID {
		timer.trackID, timer.elapsed, timer.opened = trackID, 0, false
	}
	if !playing || trackID == 0 || threshold <= 0 || timer.opened {
		timer.lastAt = time.Time{}
		return false
	}
	timer.elapsed += elapsed
	if timer.elapsed < threshold {
		return false
	}
	timer.opened = true
	return true
}

func (timer *playbackTimer) reset() { *timer = playbackTimer{} }

func (h *Home) autoExpandNowPlaying(c *ui.Context) {
	if h.route.Page == PageRoam {
		h.autoExpandTimer.reset()
		return
	}
	prefs, ok := h.host.(appPreferences)
	if !ok {
		return
	}
	_, _, minutes, mode, pane, last := prefs.AppPreferences()
	track := h.host.Playback().Current()
	if track == nil || minutes <= 0 {
		h.autoExpandTimer.reset()
		return
	}
	if !h.host.Playback().Playing() {
		h.autoExpandTimer.lastAt = time.Time{}
		return
	}
	if h.autoExpandTimer.trackID != track.ID {
		h.autoExpandTimer.trackID = track.ID
		h.autoExpandTimer.elapsed = 0
		h.autoExpandTimer.opened = false
		h.autoExpandTimer.lastAt = time.Time{}
	}
	threshold := time.Duration(minutes) * time.Minute
	now := c.Now()
	var elapsed time.Duration
	if !h.autoExpandTimer.lastAt.IsZero() {
		elapsed = now.Sub(h.autoExpandTimer.lastAt)
	}
	h.autoExpandTimer.lastAt = now
	trigger := h.autoExpandTimer.advance(track.ID, elapsed, true, threshold)
	remaining := threshold - h.autoExpandTimer.elapsed
	if remaining > 0 {
		c.After(remaining)
		return
	}
	if !trigger {
		return
	}
	h.npPane = paneIndex(last)
	if mode == "fixed" {
		h.npPane = paneIndex(pane)
	}
	h.nowPlaying = true
	h.host.Invalidate()
}
