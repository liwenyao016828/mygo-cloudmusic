package fnmusic

import (
	"testing"
	"time"
)

func TestPlaybackTimerCountsOnlyPlayingAndTriggersOncePerTrack(t *testing.T) {
	var timer playbackTimer
	threshold := time.Minute
	if timer.advance(10, 30*time.Second, true, threshold) {
		t.Fatal("triggered before threshold")
	}
	if timer.advance(10, 30*time.Second, false, threshold) {
		t.Fatal("triggered while paused")
	}
	if !timer.advance(10, 30*time.Second, true, threshold) {
		t.Fatal("did not trigger at threshold")
	}
	if timer.advance(10, time.Minute, true, threshold) {
		t.Fatal("triggered more than once for a track")
	}
	if timer.advance(11, 0, true, threshold) {
		t.Fatal("new track inherited prior elapsed time")
	}
	if !timer.advance(11, threshold, true, threshold) {
		t.Fatal("new track did not get its own threshold")
	}
}

func TestNormalizedThemeColorValidatesAndNormalizes(t *testing.T) {
	if got, ok := normalizedThemeColor(" #aBcD09 "); !ok || got != "#ABCD09" {
		t.Fatalf("got %q, %v", got, ok)
	}
	for _, input := range []string{"ABCD09", "#ABC", "#GG0000", "#12345678"} {
		if _, ok := normalizedThemeColor(input); ok {
			t.Errorf("accepted invalid color %q", input)
		}
	}
}
