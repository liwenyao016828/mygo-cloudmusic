package fnmusic

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) roamColor(root ui.Element, track *pluginapi.Track, fallback ui.Color) ui.Color {
	if track == nil || track.Album.PicURL == "" {
		h.roamTint = ui.Color{}
	} else if art := h.host.DecodedArtwork(track.Album.PicURL, 600, false); art != nil {
		h.roamTint = ui.Color{}
		if !art.Failed() {
			h.roamTint = art.Tint()
		}
	}
	tint := h.roamTint
	if tint.A == 0 {
		tint = fallback
	}
	return root.AnimateColor("roam-tint", tint, ui.Animation{Duration: 550 * time.Millisecond})
}

func roamForeground(color ui.Color) ui.Color {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	if luminance := 0.2126*linear(color.R) + 0.7152*linear(color.G) + 0.0722*linear(color.B); luminance >= 0.179 {
		return ui.RGB(0, 0, 0)
	}
	return white
}

func (h *Home) roamPage(c *ui.Context) {
	playback := h.host.Playback()
	track := playback.Current()
	if track == nil {
		top, bottom := h.insets(c)
		ui.Column(c).Fill().Padding(top, pagePad, bottom, pagePad).Center().Gap(24).Children(func() {
			ui.Icon(c, iconRadio).Size(56, 56).TextColor(h.pal.muted)
			h.roamStartButton(c)
		})
		return
	}
	width, height := c.Size()
	top, bottom := h.insets(c)
	contentWidth := width - h.sideWidth() - 2*pagePad
	stageHeight := height - top - bottom - 48
	coverSize := max(100, min(420, contentWidth*0.43, stageHeight-28))
	ui.Column(c).Fill().Padding(top+24, pagePad, bottom+24, pagePad).Center().Children(func() {
		ui.Row(c).Width(min(contentWidth, 1080)).Height(coverSize).Gap(min(76, contentWidth*0.075)).AlignItems(ui.Stretch).Children(func() {
			h.coverAtSize(c.Key("roam-artwork"), track.Album.PicURL, coverSize, 16).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Padding(6, 0).Gap(8).Children(func() {
				ui.Text(c, track.Name).FontSize(23).FontWeight(700).MaxLines(2)
				ui.Text(c, track.ArtistNames()).FontSize(13).TextColor(h.pal.muted).SingleLine()
				ui.Box(c).Height(12)
				ui.Column(c.Key("roam-lyrics")).Grow(1).MinHeight(0).Clip().Children(func() {
					h.lyricsPane(c, track, coverSize-70)
				})
			})
		})
	})
	if !h.roamRadioOn() {
		ui.Row(c.Key("roam-start-action")).Absolute().Top(top + 14).Right(pagePad).Children(func() {
			h.roamStartButton(c)
		})
	}
}

func (h *Home) roamStartButton(c *ui.Context) {
	label := "开始漫游"
	if h.roamStarting {
		label = "正在准备…"
	}
	actionPill(c, "recommend-roam", iconPlaySolid, label, true).Disabled(h.roamStarting).OnClick(h.startRoam)
}

func (h *Home) roamSkeleton(c *ui.Context) {
	ui.Row(c).Fill().Center().Gap(32).Children(func() {
		bone(c, 16).Size(216, 216)
		ui.Column(c).Gap(18).Children(func() {
			for line := range 4 {
				textBone(c.Key(line), 18, 1.4).Width(140)
			}
		})
	})
}

func (h *Home) roamRadioOn() bool {
	player := h.host.Player()
	return player != nil && player.Radio() == "fnmusic-roam"
}

func (h *Home) startRoam() {
	if h.roamStarting || h.roamRadioOn() || !h.state.Connected() || h.host.Player() == nil {
		return
	}
	h.roamStarting = true
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		tr, err := h.state.StartRoam(ctx)
		h.host.Post(func() {
			h.roamStarting = false
			h.host.Invalidate()
			if ctx.Err() != nil || h.state.Generation() != gen || h.route.Page != PageRoam {
				return
			}
			if err != nil {
				h.host.Toast("无法开始漫游，请稍后重试")
				return
			}
			if p := h.host.Player(); p != nil {
				p.PlayRadio("fnmusic-roam", []pluginapi.Track{tr}, func(request context.Context, _ pluginapi.QueueFeedCursor, got func([]pluginapi.Track, error)) {
					go func() {
						next, nextErr := h.state.NextRoam(request)
						h.host.Post(func() {
							if request.Err() != nil {
								return
							}
							if h.state.Generation() != gen {
								got(nil, nil)
								return
							}
							if nextErr == nil {
								got([]pluginapi.Track{next}, nil)
								return
							}
							if !errors.Is(nextErr, context.Canceled) {
								h.state.SetError(nextErr)
							}
							got(nil, nextErr)
						})
					}()
				})
			}
		})
	}()
}
