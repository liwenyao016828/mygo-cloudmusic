package fnmusic

import (
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// scrubState is a progress bar's own: the value dragged, while it is, and
// the levels of the music its smoke follows.
type scrubState struct {
	v float64
	// held is set while the pointer pressed on the bar is down, wherever
	// it has gone since: Pressed is false off the bar, which is thin.
	held   bool
	active bool // dragged since the last frame, to seek once let go
	level  barState
}

func secs(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// scrubber shows how far the track is, and seeks where it is dragged or
// clicked: the bar thickens under the pointer, and its knob shows. With a
// smoke color, the bar is a comet while music plays: what has played is a
// streak brightening to the playhead, which glows and trails smoke that
// rises and fades, thicker as the music is louder.
func (h *Home) scrubber(c *ui.Context, st *scrubState, track, fill ui.Color, height float32, smoke ui.Color) ui.Element {
	pl := h.host.Playback()
	dur := pl.Duration().Seconds()
	if !st.active && !st.held {
		st.v = pl.Position().Seconds()
	}
	s := ui.SliderBase(c, &st.v, 0, max(dur, 1)).Height(height).FocusRing(false).Label("播放进度").Cursor(ui.CursorPointer)
	// The press and its release come to the bar wherever the pointer is,
	// and go on to the slider, which follows the pointer.
	s.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			st.held = ev.Button == 0
		case ui.InputPointerUp:
			st.held = false
		}
		return false
	})
	pressed := st.held
	switch {
	case pressed:
		st.active = true
	case st.active:
		// Let go: there, but not right at the end, which would end the
		// song as it begins to play.
		st.active = false
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	case s.Changed():
		pl.Seek(secs(min(st.v, max(0, dur-1))))
	}
	hot := s.Hovered() || pressed
	thick := float32(4)
	if hot {
		thick = 6
	}
	if height <= 12 {
		thick /= 2
	}
	thick = s.AnimateTo("thick", thick, ui.Snappy)
	knob := float32(0)
	if hot {
		knob = 1
	}
	knob = s.AnimateTo("knob", knob, ui.Snappy)
	// The smoke settles away as the music pauses, and while dragging.
	smoking := float32(0)
	if smoke.A > 0 && h.settings.Smoke && pl.Playing() && !pl.Loading() && !st.active {
		smoking = 1
	}
	smoking = s.AnimateTo("smoke", smoking, ui.Animation{Duration: 600 * time.Millisecond})
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		at := st.v
		if !st.active {
			at = pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		y := r.Y + (r.H-thick)/2
		head, cy := r.X+r.W*frac, r.Y+r.H/2
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
		// What has downloaded, a shade lighter.
		if got, ok := pl.Downloaded(); ok && float32(got) < 1 {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W * float32(got), H: thick}, track, thick/2)
		}
		played := ui.Rect{X: r.X, Y: y, W: r.W * frac, H: thick}
		if smoking > 0.01 {
			// A streak of light, brightest at the head.
			p.FillGradient(played, ui.LinearGradient{Angle: 90, Oklab: true,
				From: fill.Mix(smoke, smoking).Alpha(0.3), To: fill.Mix(smoke, 0.8*smoking)}, thick/2)
			lv, live := pl.Levels()
			st.level.step(p.Now(), lv, live)
			bass := st.level.group(0, 6)
			drawSmoke(p, head, cy, p.Now(), bass, smoke, smoking)
			// The glow of the head, swelling with the bass, and its core.
			glow := 9 + 8*bass
			p.Shadow(ui.Rect{X: head, Y: cy}, 0, 0, 0, glow, 2.5+2.5*bass, smoke.Alpha(0.95*smoking))
			core := thick * (1 + 0.25*bass)
			p.Fill(ui.Rect{X: head - core/2, Y: cy - core/2, W: core, H: core}, white.Mix(smoke, 0.15).Alpha(smoking), core/2)
		} else if played.W > 0 {
			p.Fill(played, fill, thick/2)
		}
		if knob > 0.01 {
			k := 12 * knob
			p.Shadow(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, k/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.3))
			p.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, fill, k/2)
		}
		switch {
		case smoking > 0.01 && (pl.Playing() || smoking < 1):
			// The smoke drifts slowly, under a point a frame at 30 frames
			// a second, which show it smooth for a quarter of what a 120 Hz
			// display would draw.
			p.After(time.Second / 30)
		case pl.Playing() && !st.active && dur > 0:
			// Again when the fill has moved a pixel of the screen, which
			// takes a good part of a second, rather than every frame.
			perPixel := dur / float64(r.W*p.Scale())
			p.After(max(16*time.Millisecond, secs(perPixel)))
		}
	})
	return s
}

// Smoke from the playhead: wisps shed one after another, each drifting
// back along the bar and rising, growing and fading over its life. Where a
// wisp is follows from the time alone, so nothing is kept between frames.
const (
	smokeLife  = 1.4 // seconds
	smokeWisps = 36  // alive at once, at most
)

// drawSmoke draws the smoke of a playhead at (x, y) at now, thicker as
// loud (0 to 1) is higher, at opacity shown.
func drawSmoke(p *ui.Painter, x, y float32, now time.Time, loud float32, color ui.Color, shown float32) {
	t := float64(now.UnixMilli()) / 1000
	interval := smokeLife / smokeWisps
	first := math.Floor(t / interval)
	for j := range smokeWisps {
		k := first - float64(j)
		age := float32(t - k*interval)
		if age < 0 || age > smokeLife {
			continue
		}
		// A wisp of its own: how fast it drifts and rises, how it curls,
		// how large it grows. Quiet music sheds fewer of them.
		r := func(o float64) float32 { return lineRandom(k, o) }
		if r(5) > 0.6+0.4*loud {
			continue
		}
		f := age / smokeLife
		wx := x - age*(12+22*r(1))
		wy := y - age*(12+18*r(2)) + float32(math.Sin(float64(age)*(2.5+2*float64(r(3)))+float64(r(4))*2*math.Pi))*6*f
		size := 3 + f*(12+10*r(4))
		alpha := 0.5 * float32(math.Pow(float64(1-f), 1.4)) * shown * (0.75 + 0.5*loud)
		p.Shadow(ui.Rect{X: wx, Y: wy}, 0, 0, 0, size, size*0.45, color.Alpha(alpha))
	}
}

// tickTimes redraws the view as the next second of the track begins, for
// the times shown.
func (h *Home) tickTimes(c *ui.Context) {
	if h.host.Playback().Playing() && h.host.Playback().Ready() {
		pos := h.host.Playback().Position()
		c.After(time.Second - pos%time.Second + 10*time.Millisecond)
	}
}

// volumeButton is the speaker, which opens the volume in a popover above
// it, as an AppKit popover: a native slider standing up, the volume in
// percent over it. The wheel over the speaker turns it up and down
// without opening it.
func (h *Home) volumeButton(c *ui.Context, color ui.Color) {
	b := iconButton(c.Key("volume-button"), volumeIcon(h.volume), 16, color, "音量")
	if b.Clicked() {
		h.volumeOpen = !h.volumeOpen
	}
	b.HandleInput(func(ev ui.InputEvent) bool { return h.scrollVolume(ev) })
	pop := popoverColors(h.pal.dark)
	ui.PopoverBase(c.Key("volume-popover"), b, &h.volumeOpen, func(panel ui.Element) {
		const arrow = 7
		panel.AttachTo(b, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, arrow+3, 0).Width(52).Padding(11, 0, 12, 0).
			Radius(12).Background(pop.fill).Border(0.5, pop.edge).Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, 0.2)).
			AlignItems(ui.Center).Gap(8).Label("音量")
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			// The arrow pointing at the speaker, its sides edged as the
			// panel is, over the panel's border.
			cx, foot := r.X+r.W/2, r.Y+r.H
			tip := (&ui.Path{}).MoveTo(cx-arrow-1, foot-0.75).LineTo(cx-1.2, foot+arrow-1.2).
				QuadTo(cx, foot+arrow, cx+1.2, foot+arrow-1.2).LineTo(cx+arrow+1, foot-0.75).Close()
			p.FillPath(tip, pop.fill)
			edge := (&ui.Path{}).MoveTo(cx-arrow-1, foot).LineTo(cx-1.2, foot+arrow-1.2).
				QuadTo(cx, foot+arrow, cx+1.2, foot+arrow-1.2).LineTo(cx+arrow+1, foot)
			p.StrokePath(edge, 0.5, pop.edge)
		})
		ui.Textf(c, "%d%%", int(h.volume*100+0.5)).FontSize(11).FontWeight(500).FontFeatures("tnum").TextColor(h.pal.muted)
		h.nativeVolumeSlider(c, pop)
	})
}

// nativeVolumeSlider is a vertical slider as AppKit draws one: a thin
// track, filled with the accent from the foot to a round knob.
func (h *Home) nativeVolumeSlider(c *ui.Context, pop popover) {
	const knob, track = 20, 4
	s := ui.SliderBase(c.Key("volume"), &h.volume, 0, 1).Vertical().Size(knob+8, 124).PaddingY(knob / 2).
		Step(0.01).AutoFocus().FocusRing(false).Label("音量")
	if s.Changed() {
		h.host.SetVolume(h.volume)
	}
	s.HandleInput(func(ev ui.InputEvent) bool { return h.scrollVolume(ev) })
	pressed := s.Pressed()
	v := float32(h.volume)
	accent := h.pal.accent
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		top, foot := r.Y+knob/2, r.Y+r.H-knob/2
		x := r.X + (r.W-track)/2
		y := foot - (foot-top)*v
		p.Fill(ui.Rect{X: x, Y: top - track/2, W: track, H: foot - top + track}, pop.track, track/2)
		p.Fill(ui.Rect{X: x, Y: y, W: track, H: foot - y + track/2}, accent, track/2)
		k := ui.Rect{X: r.X + (r.W-knob)/2, Y: y - knob/2, W: knob, H: knob}
		p.Shadow(k, knob/2, 0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.3))
		p.Shadow(k, knob/2, 0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.12))
		fill := pop.knob
		if pressed {
			fill = fill.Mix(ui.RGB(0, 0, 0), 0.06)
		}
		p.Fill(k, fill, knob/2)
		p.Stroke(k, ui.RGBA(0, 0, 0, 0.08), knob/2, 0.5)
	})
}

// scrollVolume turns the volume up as the wheel or the fingers scroll up.
func (h *Home) scrollVolume(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputScroll {
		return false
	}
	h.volume = min(1, max(0, h.volume-float64(ev.DY)/400))
	h.host.SetVolume(h.volume)
	return true
}

// volumeIcon is the speaker for volume v: silent, or with one or two waves.
func volumeIcon(v float64) *ui.SVG {
	switch {
	case v == 0:
		return iconMute
	case v < 0.4:
		return iconVolumeLow
	default:
		return iconVolume
	}
}

// muteButton is the speaker, which mutes and unmutes.
func (h *Home) muteButton(c *ui.Context, color ui.Color) {
	icon := iconVolume
	if h.volume == 0 {
		icon = iconMute
	}
	if iconButton(c.Key("mute"), icon, 16, color, "静音").Clicked() {
		if h.volume > 0 {
			h.mutedFrom, h.volume = h.volume, 0
		} else {
			h.volume = max(h.mutedFrom, 0.5)
		}
		h.host.SetVolume(h.volume)
	}
}

// volumeSlider is a slim slider with the speaker before it, which mutes.
func (h *Home) volumeSlider(c *ui.Context, color, track ui.Color, width float32) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		h.muteButton(c, color)
		s := ui.SliderBase(c.Key("volume"), &h.volume, 0, 1).Width(width).Height(16).FocusRing(false).Label("音量")
		if s.Changed() {
			h.host.SetVolume(h.volume)
		}
		hot := s.Hovered() || s.Pressed()
		thick := float32(4)
		if hot {
			thick = 5
		}
		thick = s.AnimateTo("thick", thick, ui.Snappy)
		v := float32(h.volume)
		s.Draw(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + (r.H-thick)/2
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
			p.Fill(ui.Rect{X: r.X, Y: y, W: max(thick, r.W*v), H: thick}, color, thick/2)
		})
	})
}

// transport is the row of controls: playback mode, previous, play and next.
func (h *Home) transport(c *ui.Context, color, dim, on ui.Color, size float32, showQueue bool) {
	pl := h.host.Playback()
	ui.Row(c).Gap(size * 0.5).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		if showQueue {
			h.playbackModeButton(c, dim, on, size)
		} else {
			shuffle := dim
			if pl.Shuffle() {
				shuffle = on
			}
			if iconButton(c.Key("shuffle"), iconTransportShuffle, size*0.62, shuffle, "随机播放").Clicked() {
				pl.ToggleShuffle()
				h.host.Invalidate()
			}
		}
		if iconButton(c.Key("prev"), iconPrev, size*0.85, color, "上一首").Clicked() {
			pl.Prev()
		}
		if playButton(c.Key("play"), pl.Playing(), size*1.25, color).Clicked() {
			pl.TogglePlay()
		}
		if iconButton(c.Key("next"), iconNext, size*0.85, color, "下一首").Clicked() {
			pl.Next()
		}
		if showQueue {
			if iconButton(c.Key("queue"), iconQueue, size*0.85, dim, "播放队列").Disabled(pl.Current() == nil).Clicked() {
				h.nowPlaying = true
				h.choosePane(paneQueue)
			}
			return
		}
		repeat, repeatIcon := dim, iconRepeat
		if pl.Repeat() != pluginapi.RepeatOff {
			repeat = on
		}
		if pl.Repeat() == pluginapi.RepeatOne {
			repeatIcon = iconRepeat1
		}
		if iconButton(c.Key("repeat"), repeatIcon, size*0.62, repeat, "循环").Clicked() {
			pl.CycleRepeat()
			h.host.Invalidate()
		}
	})
}

func (h *Home) playbackModeButton(c *ui.Context, dim, on ui.Color, size float32) {
	pl := h.host.Playback()
	shuffle, repeat := pl.Shuffle(), pl.Repeat()
	modeIcon, modeColor, modeLabel := iconOrder, dim, "顺序播放"
	switch {
	case shuffle:
		modeIcon, modeColor, modeLabel = iconTransportShuffle, on, "随机播放"
	case repeat == pluginapi.RepeatAll:
		modeIcon, modeColor, modeLabel = iconRepeat, on, "循环播放"
	case repeat == pluginapi.RepeatOne:
		modeIcon, modeColor, modeLabel = iconRepeat1, on, "单曲循环"
	}
	if iconButton(c.Key("play-mode"), modeIcon, size*0.85, modeColor, modeLabel).Tooltip(modeLabel).Clicked() {
		switch {
		case shuffle:
			pl.ToggleShuffle()
			if repeat == pluginapi.RepeatAll {
				pl.CycleRepeat()
			}
			if repeat != pluginapi.RepeatOff {
				pl.CycleRepeat()
			}
		case repeat == pluginapi.RepeatOne:
			pl.CycleRepeat()
			pl.ToggleShuffle()
		default:
			pl.CycleRepeat()
		}
		h.host.Invalidate()
	}
}

// playerBar runs along the foot of the content: what plays, its controls
// and its progress, and the volume.
func (h *Home) playerBar(c *ui.Context) {
	p := h.pal
	pl := h.host.Playback()
	tr := pl.Current()
	h.tickTimes(c)

	// A floating dock capsule over the foot of the page, frost glass over
	// whatever scrolls beneath it: Apple's dock carries this shape, and the
	// island keeps the player's controls together. It stays inside the
	// content's column, so that it never covers the navigation.
	width, _ := c.Size()
	height := dockHeight(c)
	side := h.sideWidth()
	available := width - side - 2*dockInset
	barWidth := min(available, max(float32(560), min(float32(1040), available*0.96)))
	rightInset := (width - side - barWidth) / 2
	leftInset := side + rightInset
	ui.Box(c.Key("player-dock")).Absolute().Left(leftInset).Right(rightInset).Bottom(dockInset/2).
		Height(height).Radius(playerBarRadius).
		Material(glass.Glass{Style: glass.Regular, Tint: p.bg.Alpha(h.materialOpacity())}).
		Border(1, p.hairline).Shadow(0, 18, 44, -12, p.cardShade)
	const controls = 2*32 + 4
	coverSize := height - 20
	ui.Row(c.Key("dock-controls")).Absolute().Left(leftInset).Right(rightInset).Bottom(dockInset/2).Height(height).
		Padding(10, 16, 2, 16).Gap(12).AlignItems(ui.Center).Children(func() {
		// What plays.
		ui.Row(c).Grow(1).Basis(0).MinWidth(150).Children(func() {
			if tr == nil {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(coverSize, coverSize).Radius(8).Background(p.hover).Center().Children(func() {
						ui.Icon(c, iconNote).Size(18, 18).TextColor(p.faint)
					})
					ui.Text(c, "未在播放").FontSize(13).TextColor(p.muted)
				})
				return
			}
			info := ui.ButtonBase(c.Key("info")).Gap(12).AlignItems(ui.Center).FocusRing(false).Shrink(1).MinWidth(0).Label("打开正在播放")
			hovered := info.Hovered()
			info.Children(func() {
				ui.Box(c).Size(coverSize, coverSize).Shrink(0).Children(func() {
					h.cover(c, tr.Album.PicURL, 120, coverSize, 8).Shadow(0, 2, 8, 0, p.cardShade)
					if hovered {
						ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(8).Center().
							Background(ui.RGBA(0, 0, 0, 0.35)).TextColor(ui.RGB(255, 255, 255)).Children(func() {
							ui.Icon(c, iconDown).Size(18, 18).Rotate(180)
						})
					}
				})
				ui.Column(c).Shrink(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, tr.Name).FontSize(13.5).FontWeight(600).SingleLine()
					// What it is waiting on shows in place of the artists.
					var sub string
					color := p.muted
					switch {
					case pl.Loading():
						sub = pluginapi.PlaybackLoadingText(pl)
					case pl.Err() != "":
						sub, color = pl.Err(), p.accent
					}
					if sub == "" {
						h.artistLinks(c, tr, p.muted, p.text).FontSize(12).SingleLine()
					} else {
						ui.Text(c, sub).FontSize(12).TextColor(color).SingleLine()
					}
				})
			})
			if info.Clicked() {
				h.nowPlaying = true
			}
		})

		ui.Row(c).Grow(1).Basis(0).Justify(ui.Center).AlignItems(ui.Center).Gap(8).Children(func() {
			if tr != nil {
				h.likeButton(c.Key("dock-like"), tr, 18, p.muted)
			}
			h.transport(c, p.text, p.muted, p.accent, 18, true)
		})

		// Cast and volume.
		ui.Row(c).Grow(1).Basis(0).MinWidth(controls).Justify(ui.End).AlignItems(ui.Center).Gap(4).Children(func() {
			if tr != nil && barWidth >= 720 {
				ui.Text(c, clock(pl.Position())+" / "+clock(pl.Duration())).FontSize(11).FontFeatures("tnum").TextColor(p.faint).SingleLine().Margin(0, 8, 0, 0)
			}
			if iconButton(c.Key("dock-lyrics"), iconLyrics, 18, p.text.Alpha(0.75), "歌词").Disabled(tr == nil).Clicked() {
				h.nowPlaying = true
				h.choosePane(paneLyrics)
			}
			h.volumeButton(c, p.text.Alpha(0.75))
			h.castButton(c, p)
		})
	})
	h.scrubber(c.Key("bar-scrub"), &h.barScrub, p.press, p.accent, 12, ui.Transparent).
		Absolute().Left(leftInset + 16).Right(rightInset + 16).Bottom(dockInset/2 + height - 12).Disabled(tr == nil || pl.Duration() <= 0)
}

func dockHeight(c *ui.Context) float32 {
	width, _ := c.Size()
	return min(playerBarHeight, max(float32(54), width*0.052))
}
