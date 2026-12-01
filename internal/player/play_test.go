package player

import (
	"testing"

	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// Play starts a paused queue without reversing playback intent or restarting a loading track.
func TestPlayStartsPausedQueue(t *testing.T) {
	p := New(func(func()) {})
	p.Cue([]pluginapi.Track{{ID: 7}})
	if p.Playing() {
		t.Fatal("a cued queue started playing before Play")
	}
	p.Start()
	if !p.Playing() {
		t.Fatal("Play did not start the paused queue")
	}
	p.Start()
	if !p.Playing() {
		t.Fatal("Play reversed an already playing queue")
	}
}
