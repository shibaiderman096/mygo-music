package player

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"mygo-music/internal/music"
)

// Mode radio keeps the current track, deduplicates recommendations, and puts a playing recommendation back after the saved current track when leaving.
func TestModeRadioContinuesAndRestoresQueue(t *testing.T) {
	p := &Player{
		queue:   tracks("a", "b", "c", "d"),
		order:   []int{2, 0, 3, 1},
		at:      1,
		track:   &music.Track{ID: "a", Source: "s"},
		shuffle: true,
		repeat:  RepeatAll,
		pending: 27 * time.Second,
	}
	current := p.track
	var gotFeed func([]music.Track)
	if !p.StartModeRadio("heart", tracks("a", "x", "x"), func(got func([]music.Track)) {
		gotFeed = got
	}) {
		t.Fatal("mode radio did not start")
	}
	if p.track != current || p.Playing() || p.Position() != 27*time.Second {
		t.Fatalf("current changed to %p, playing %v at %v", p.track, p.Playing(), p.Position())
	}
	if !p.ModeRadio() || p.Radio() != "heart" {
		t.Fatalf("mode radio state is %v, %q", p.ModeRadio(), p.Radio())
	}
	if got := played(p); !slices.Equal(got, []string{"c", "[a]", "x"}) {
		t.Fatalf("initial mode queue %v", got)
	}
	if gotFeed == nil {
		t.Fatal("mode radio did not ask for more")
	}
	gotFeed(tracks("x", "y"))
	if got := played(p); !slices.Equal(got, []string{"c", "[a]", "x", "y"}) {
		t.Fatalf("continued mode queue %v", got)
	}

	p.at = 2
	p.track = &p.queue[p.order[p.at]]
	recommendation := p.track
	p.EndRadio()
	want := []string{"c", "a", "[x]", "d", "b"}
	if got := played(p); !slices.Equal(got, want) {
		t.Fatalf("restored queue %v, want %v", got, want)
	}
	if p.track != recommendation || p.ModeRadio() || p.Radio() != "" {
		t.Fatalf("ending mode radio changed current or mode state: %v, %q", p.ModeRadio(), p.Radio())
	}
	if !p.shuffle || p.repeat != RepeatAll {
		t.Fatalf("restored shuffle %v, repeat %v", p.shuffle, p.repeat)
	}
}

// A late mode-radio feed is ignored after leaving, and the saved order resumes unchanged.
func TestModeRadioEndDropsLateFeed(t *testing.T) {
	p := &Player{at: 1, shuffle: true, repeat: RepeatOne, queue: tracks("a", "b", "c"), order: []int{2, 0, 1}}
	p.track = &p.queue[0]
	var late func([]music.Track)
	if !p.StartModeRadio("heart", tracks("x"), func(got func([]music.Track)) { late = got }) {
		t.Fatal("mode radio did not start")
	}
	p.EndRadio()
	late(tracks("late"))
	if got := played(p); !slices.Equal(got, []string{"c", "[a]", "b"}) {
		t.Fatalf("late feed changed restored queue to %v", got)
	}
	if p.ModeRadio() || !p.shuffle || p.repeat != RepeatOne {
		t.Fatalf("mode state after end: mode %v, shuffle %v, repeat %v", p.ModeRadio(), p.shuffle, p.repeat)
	}
}

// A mode-radio Session retains its original queue through JSON save and restore.
func TestModeRadioSessionSnapshot(t *testing.T) {
	p := &Player{at: 1, queue: tracks("a", "b", "c"), order: []int{2, 0, 1}, shuffle: true, repeat: RepeatAll}
	p.track = &p.queue[0]
	if !p.StartModeRadio("heart", tracks("x"), func(func([]music.Track)) {}) {
		t.Fatal("mode radio did not start")
	}
	saved, ok := p.Session()
	if !ok || !saved.ModeRadio || saved.ModeSnapshot == nil {
		t.Fatalf("mode radio session %+v, ok %v", saved, ok)
	}
	b, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var restored Session
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	q := New(func(func()) {})
	q.Restore(restored)
	q.AttachRadio("heart", func(func([]music.Track)) {})
	if !q.ModeRadio() {
		t.Fatal("restored mode radio was replaced while attaching its feed")
	}
	q.EndRadio()
	if got := played(q); !slices.Equal(got, []string{"c", "[a]", "b"}) {
		t.Fatalf("session restored queue %v", got)
	}
}

// Setting the same shuffle mode leaves an established randomized order intact.
func TestSetPlaybackModeKeepsExistingShuffleOrder(t *testing.T) {
	p := &Player{queue: tracks("a", "b", "c", "d"), order: []int{2, 0, 3, 1}, at: 1, shuffle: true}
	order := slices.Clone(p.order)
	p.SetPlaybackMode(true, RepeatOne)
	if !slices.Equal(p.order, order) || p.at != 1 || p.repeat != RepeatOne {
		t.Fatalf("order %v, at %d, repeat %v", p.order, p.at, p.repeat)
	}
}

// Starting mode radio without a current track plays recommendations in their given order.
func TestModeRadioStartsRecommendationsWithoutCurrent(t *testing.T) {
	p := &Player{post: func(func()) {}, at: -1, shuffle: true}
	if !p.StartModeRadio("heart", tracks("a", "b", "c"), func(func([]music.Track)) {}) {
		t.Fatal("mode radio did not start")
	}
	if p.Current() == nil || p.Current().ID != "a" || !p.ModeRadio() {
		t.Fatalf("current %v, mode %v", p.Current(), p.ModeRadio())
	}
	if got := played(p); len(got) != 3 || got[0] != "[a]" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("recommendations started in order %v", got)
	}
}

// Recommendations arriving while the old radio awaits its feed start without leaving the player awaiting.
func TestModeRadioResumesFromAwaiting(t *testing.T) {
	p := &Player{
		post:     func(func()) {},
		queue:    tracks("a", "b"),
		order:    []int{0, 1},
		at:       0,
		playing:  true,
		awaiting: true,
	}
	p.track = &p.queue[0]
	if !p.StartModeRadio("heart", tracks("x"), func(func([]music.Track)) {}) {
		t.Fatal("mode radio did not start")
	}
	if p.Current() == nil || p.Current().ID != "x" || p.awaiting || !p.Loading() {
		t.Fatalf("current %v, awaiting %v, loading %v", p.Current(), p.awaiting, p.Loading())
	}
}

// Leaving an awaiting mode radio resumes the next track from the saved queue.
func TestModeRadioEndWhileAwaitingResumesSavedQueue(t *testing.T) {
	for _, test := range []struct {
		name        string
		queue       []string
		repeat      RepeatMode
		wantCurrent string
		wantPlaying bool
	}{
		{name: "off continues queue", queue: []string{"a", "b", "c"}, repeat: RepeatOff, wantCurrent: "b", wantPlaying: true},
		{name: "all continues queue", queue: []string{"a", "b", "c"}, repeat: RepeatAll, wantCurrent: "b", wantPlaying: true},
		{name: "one repeats current", queue: []string{"a", "b", "c"}, repeat: RepeatOne, wantCurrent: "x", wantPlaying: true},
		{name: "all wraps queue", queue: []string{"a"}, repeat: RepeatAll, wantCurrent: "a", wantPlaying: true},
		{name: "off stops at queue end", queue: []string{"a"}, repeat: RepeatOff, wantCurrent: "x", wantPlaying: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := &Player{
				post:    func(func()) {},
				queue:   tracks(test.queue...),
				order:   make([]int, len(test.queue)),
				at:      0,
				playing: true,
				repeat:  test.repeat,
			}
			for i := range p.order {
				p.order[i] = i
			}
			p.track = &p.queue[0]
			if !p.StartModeRadio("heart", tracks("x"), nil) {
				t.Fatal("mode radio did not start")
			}
			p.at = len(p.order) - 1
			p.track = &p.queue[p.order[p.at]]
			p.awaiting = true
			p.EndRadio()

			if p.Current() == nil || p.Current().ID != test.wantCurrent || p.awaiting || p.playing != test.wantPlaying {
				t.Fatalf("after leaving awaiting mode, current %v, awaiting %v, playing %v", p.Current(), p.awaiting, p.playing)
			}
		})
	}
}

// Shuffle and repeat controls leave mode radio before changing the saved queue.
func TestPlaybackModeControlsLeaveModeRadio(t *testing.T) {
	for _, test := range []struct {
		name    string
		change  func(*Player)
		shuffle bool
		repeat  RepeatMode
	}{
		{name: "shuffle", change: (*Player).ToggleShuffle, shuffle: false, repeat: RepeatAll},
		{name: "repeat", change: (*Player).CycleRepeat, shuffle: true, repeat: RepeatOne},
		{name: "set", change: func(p *Player) { p.SetPlaybackMode(false, RepeatOff) }, shuffle: false, repeat: RepeatOff},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := &Player{
				queue:   tracks("a", "b", "c"),
				order:   []int{2, 0, 1},
				at:      1,
				shuffle: true,
				repeat:  RepeatAll,
			}
			p.track = &p.queue[0]
			if !p.StartModeRadio("heart", tracks("x"), func(func([]music.Track)) {}) {
				t.Fatal("mode radio did not start")
			}
			test.change(p)
			if p.ModeRadio() || p.shuffle != test.shuffle || p.repeat != test.repeat {
				t.Fatalf("mode %v, shuffle %v, repeat %v", p.ModeRadio(), p.shuffle, p.repeat)
			}
			if p.Current().ID != "a" {
				t.Fatalf("current changed to %s", p.Current().ID)
			}
		})
	}
}

// Turning shuffle off after a recommendation starts keeps every unplayed original track in the queue.
func TestModeRadioRecommendationThenDisableShuffleKeepsQueue(t *testing.T) {
	p := &Player{
		queue:   tracks("a", "b", "c", "d"),
		order:   []int{2, 0, 3, 1},
		at:      1,
		shuffle: true,
	}
	p.track = &p.queue[p.order[p.at]]
	if !p.StartModeRadio("heart", tracks("x"), nil) {
		t.Fatal("mode radio did not start")
	}
	p.at = 2
	p.track = &p.queue[p.order[p.at]]
	p.EndRadio()
	p.ToggleShuffle()

	want := []string{"a", "[x]", "b", "c", "d"}
	if got := played(p); !slices.Equal(got, want) {
		t.Fatalf("queue after disabling shuffle is %v, want %v", got, want)
	}
}

// RepeatOne advances through mode-radio recommendations instead of restarting the current track.
func TestModeRadioRepeatOneAdvances(t *testing.T) {
	p := &Player{
		post:    func(func()) {},
		queue:   tracks("a", "b"),
		order:   []int{0, 1},
		at:      0,
		repeat:  RepeatOne,
		playing: true,
	}
	p.track = &p.queue[0]
	p.StartModeRadio("heart", tracks("b"), nil)
	if next, ok := p.upNext(); !ok || next.ID != "b" {
		t.Fatal("repeat one prevented preloading the recommendation")
	}
	p.ended()

	if p.at != 1 || p.Current() == nil || p.Current().ID != "b" {
		t.Fatalf("ended mode radio at %d with current %v", p.at, p.Current())
	}
}

// A recommendation matching a later duplicate in the saved queue resumes at that duplicate.
func TestModeRadioRestoresDuplicateFromOriginalQueue(t *testing.T) {
	p := &Player{
		queue: tracks("x", "a", "x", "b"),
		order: []int{1, 0, 2, 3},
		at:    0,
	}
	p.track = &p.queue[p.order[p.at]]
	if !p.StartModeRadio("heart", tracks("x"), nil) {
		t.Fatal("mode radio did not start")
	}
	p.at = 1
	p.track = &p.queue[p.order[p.at]]
	p.EndRadio()

	want := []string{"a", "[x]", "x", "b"}
	if got := played(p); !slices.Equal(got, want) {
		t.Fatalf("restored duplicate queue is %v, want %v", got, want)
	}
}

// A recommendation matching an already-played duplicate is skipped without moving the saved cursor.
func TestModeRadioDoesNotResumeAtPastDuplicate(t *testing.T) {
	p := &Player{queue: tracks("x", "a", "b"), order: []int{0, 1, 2}, at: 1}
	p.track = &p.queue[1]
	current := p.track
	if !p.StartModeRadio("heart", tracks("x"), nil) {
		t.Fatal("mode radio did not start")
	}
	if got := played(p); !slices.Equal(got, []string{"x", "[a]"}) {
		t.Fatalf("mode queue with duplicate recommendation is %v", got)
	}
	p.EndRadio()

	want := []string{"x", "[a]", "b"}
	if got := played(p); !slices.Equal(got, want) {
		t.Fatalf("restored queue is %v, want %v", got, want)
	}
	if p.Current() != current {
		t.Fatal("restoring duplicate recommendation changed the original current track")
	}
}

// Empty recommendations preserve an active track, while an empty start without a track is rejected.
func TestModeRadioEmptyRecommendations(t *testing.T) {
	p := &Player{queue: tracks("a", "b"), order: []int{0, 1}, at: 0}
	p.track = &p.queue[0]
	current := p.track
	if !p.StartModeRadio("heart", nil, nil) {
		t.Fatal("mode radio did not continue the current track")
	}
	if p.Current() != current || !p.ModeRadio() || !slices.Equal(played(p), []string{"[a]"}) {
		t.Fatalf("empty recommendations changed current or queue: current %v, queue %v", p.Current(), played(p))
	}

	empty := &Player{at: -1}
	if empty.StartModeRadio("heart", nil, nil) || empty.ModeRadio() {
		t.Fatalf("empty start returned mode %v", empty.ModeRadio())
	}
}

// Leaving after Previous returns to the same occurrence in the saved history.
func TestModeRadioPreviousRestoresHistory(t *testing.T) {
	p := &Player{post: func(func()) {}, queue: tracks("a", "b", "c"), order: []int{0, 1, 2}, at: 1}
	p.track = &p.queue[1]
	p.StartModeRadio("heart", tracks("x", "y"), nil)
	p.Prev()
	p.EndRadio()
	if got := played(p); !slices.Equal(got, []string{"[a]", "b", "c"}) {
		t.Fatalf("previous duplicated the song in the restored queue: %v", got)
	}
}

// Selecting a different repeat mode while the feed is pending advances by the new preference.
func TestModeRadioChangeWhileAwaiting(t *testing.T) {
	p := &Player{post: func(func()) {}, queue: tracks("a", "b"), order: []int{0, 1}, at: 0, repeat: RepeatOne}
	p.track = &p.queue[0]
	p.StartModeRadio("heart", nil, func(func([]music.Track)) {})
	p.Next()
	if !p.awaiting {
		t.Fatal("expected to be waiting for the station")
	}
	p.SetPlaybackMode(false, RepeatOff)
	if p.awaiting || p.ModeRadio() || p.Current().ID != "b" {
		t.Fatalf("switching to in order while waiting resumed %v", played(p))
	}
}

// Starting an ordinary queue ends mode radio and ignores its late feed.
func TestModeRadioSwitchesToOrdinaryQueue(t *testing.T) {
	p := &Player{post: func(func()) {}, queue: tracks("a", "b"), order: []int{0, 1}, at: 0}
	p.track = &p.queue[0]
	var late func([]music.Track)
	if !p.StartModeRadio("heart", tracks("x"), func(got func([]music.Track)) { late = got }) {
		t.Fatal("mode radio did not start")
	}
	p.PlayQueue(tracks("new", "next"), 0)
	late(tracks("late"))

	want := []string{"[new]", "next"}
	if p.ModeRadio() || !slices.Equal(played(p), want) {
		t.Fatalf("ordinary queue switch left mode %v and queue %v", p.ModeRadio(), played(p))
	}
}
