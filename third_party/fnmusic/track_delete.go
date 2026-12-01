package fnmusic

import (
	"strings"

	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// RequestDeleteTracks opens the deletion confirmation for songs. The file
// path comes from the server, since a track in a playlist carries none.
func (h *Home) RequestDeleteTracks(tracks []pluginapi.Track) {
	if h == nil || h.state == nil || len(tracks) == 0 || h.deleteTrackBusy {
		return
	}
	if !h.state.Connected() || !h.state.FolderViewEnabled() {
		h.host.Toast("飞牛音乐未连接，无法删除文件")
		return
	}
	refs := make([]string, 0, len(tracks))
	for _, tr := range tracks {
		if tr.Ref != "" {
			refs = append(refs, tr.Ref)
		}
	}
	if len(refs) == 0 {
		h.host.Toast("这首歌曲没有可删除的文件")
		return
	}
	first := tracks[0]
	h.deleteTrackRefs = refs
	h.deleteTrackName, h.deleteTrackArtists = first.Name, first.ArtistNames()
	h.deleteTrackPath, h.deleteTrackPathError = "", ""
	h.deleteTrackConfirmOpen, h.deleteTrackBusy, h.deleteTrackPathLoading = false, false, true
	h.deleteTrackOpen = true
	client, gen := h.state.Client(), h.state.Generation()
	scoped, ctx := client.WithContext(h.scope), h.scope
	go func() {
		paths := make([]string, len(refs))
		var failed error
		for i, ref := range refs {
			filePath, err := scoped.TrackPath(ref)
			if err != nil {
				failed = err
				continue
			}
			paths[i] = filePath
		}
		h.postCurrent(gen, func() {
			if ctx.Err() != nil || !h.deleteTrackOpen || !sameRefs(h.deleteTrackRefs, refs) {
				return
			}
			h.deleteTrackPathLoading = false
			h.deleteTrackPath = strings.Join(paths, "\n")
			if failed != nil {
				h.deleteTrackPathError = "读取文件路径失败：" + failed.Error()
			} else {
				for _, filePath := range paths {
					if strings.TrimSpace(filePath) == "" {
						h.deleteTrackPathError = "没有找到可删除的本地文件"
						break
					}
				}
			}
			h.host.Invalidate()
		})
	}()
}

// askDeleteTracks asks once more before deleting files for good.
func (h *Home) askDeleteTracks() {
	if !h.deleteTrackOpen || h.deleteTrackBusy || len(h.deleteTrackRefs) == 0 || h.deleteTrackPathLoading || strings.TrimSpace(h.deleteTrackPath) == "" || h.deleteTrackPathError != "" {
		return
	}
	h.deleteTrackOpen = false
	h.deleteTrackConfirmOpen = true
}

// cancelDeleteTracks closes both steps of the deletion.
func (h *Home) cancelDeleteTracks() {
	if h.deleteTrackBusy {
		return
	}
	h.resetDeleteTracks()
}

// resetDeleteTracks forgets the songs to delete and both confirmations.
func (h *Home) resetDeleteTracks() {
	h.deleteTrackOpen, h.deleteTrackConfirmOpen = false, false
	h.deleteTrackRefs, h.deleteTrackName, h.deleteTrackArtists, h.deleteTrackPath = nil, "", "", ""
	h.deleteTrackPathLoading, h.deleteTrackPathError = false, ""
}

// confirmDeleteTracks deletes the songs and their files. Files are deleted
// permanently, so the listener has confirmed twice by now.
func (h *Home) confirmDeleteTracks() {
	refs := h.deleteTrackRefs
	if !h.deleteTrackConfirmOpen || len(refs) == 0 || h.deleteTrackBusy {
		return
	}
	h.deleteTrackBusy = true
	h.deleteTracks(refs)
}

func sameRefs(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
