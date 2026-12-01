package fnmusic

import "github.com/waygu-music-plugin/sdk/pluginapi"

// queuePruner is implemented by the host's player to remove songs without
// replaying the queue.
type queuePruner interface {
	RemoveTracks([]pluginapi.Track)
}

// removeDeletedFromQueue takes deleted songs out of the queue, keeping the
// song playing at its position, or moving on when it is one of them.
func (h *Home) removeDeletedFromQueue(refs []string) {
	if h == nil || h.host == nil || len(refs) == 0 {
		return
	}
	player := h.host.Player()
	if player == nil {
		return
	}
	deleted := make(map[string]bool, len(refs))
	for _, ref := range refs {
		if ref != "" {
			deleted[ref] = true
		}
	}
	if len(deleted) == 0 {
		return
	}
	deletedTrack := func(tr pluginapi.Track) bool {
		return tr.Source == "fn" && deleted[tr.Ref]
	}
	queue := player.Queue()
	current := player.Current()
	order, at := player.PlayOrder()
	if len(queue) == 0 || len(order) == 0 {
		return
	}
	kept := make([]pluginapi.Track, 0, len(queue))
	for _, tr := range queue {
		if !deletedTrack(tr) {
			kept = append(kept, tr)
		}
	}
	if len(kept) == len(queue) {
		return
	}
	if pruner, ok := player.(queuePruner); ok {
		pruner.RemoveTracks(removedTracks(queue, deletedTrack))
		return
	}
	playback := h.host.Playback()
	if playback == nil {
		return
	}
	if current != nil && !deletedTrack(*current) {
		position, playing := playback.Position(), playback.Playing()
		player.PlayQueue(kept, indexOfTrack(kept, current.Ref))
		playback.Seek(position)
		if !playing {
			playback.TogglePlay()
		}
		return
	}
	// The song playing is gone: play the next one that is not.
	next := -1
	for k := at; k < len(order); k++ {
		if tr := queue[order[k]]; !deletedTrack(tr) {
			next = indexOfTrack(kept, tr.Ref)
			break
		}
	}
	if next < 0 {
		for k := 0; k < at && k < len(order); k++ {
			if tr := queue[order[k]]; !deletedTrack(tr) {
				next = indexOfTrack(kept, tr.Ref)
				break
			}
		}
	}
	if next < 0 {
		next = 0
	}
	player.PlayQueue(kept, next)
}

func removedTracks(queue []pluginapi.Track, deleted func(pluginapi.Track) bool) []pluginapi.Track {
	removed := make([]pluginapi.Track, 0)
	for _, tr := range queue {
		if deleted(tr) {
			removed = append(removed, tr)
		}
	}
	return removed
}

func indexOfTrack(tracks []pluginapi.Track, ref string) int {
	for i := range tracks {
		if tracks[i].Ref == ref {
			return i
		}
	}
	return 0
}
