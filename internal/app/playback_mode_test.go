package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

// playbackModeApp starts with newTestApp and makes another source active, so
// the test can give the source the id and capabilities the playback menu needs.
func playbackModeApp(sourceID string, missing ...string) (*app, *library, *fakeSource) {
	a := newTestApp()
	src := newFakeSource(sourceID)
	for _, capability := range missing {
		delete(src.caps, capability)
	}
	lib := addFake(a, src)
	a.library = lib
	a.libSig.Set(lib)
	a.settings.Source = lib.id
	a.route.Set(route{page: pageHome, src: lib.id})
	lib.account = &music.Account{ID: "listener"}
	station := music.Station{ID: "heartbeat", Name: T("Heartbeat mode")}
	src.stations = func() ([]music.Station, error) { return []music.Station{station}, nil }
	lib.stations = []music.Station{station}
	lib.stationsOnce = true
	return a, lib, src
}

func selectPlaybackMode(t *testing.T, tt *ui.Tester, item string) {
	t.Helper()
	if err := tt.Click(T("Playback mode")); err != nil {
		t.Fatalf("open playback mode menu: %v", err)
	}
	if err := tt.ChooseMenuItem(T(item)); err != nil {
		t.Fatalf("choose %q: %v; menu shows %q", T(item), err, tt.Menu())
	}
	tt.Frame()
}

// Only Netease with both station capabilities gets the playback mode menu;
// other sources keep their shuffle control and its existing action.
func TestPlaybackModeMenuRequiresNeteaseStations(t *testing.T) {
	tests := []struct {
		name     string
		sourceID string
		missing  []string
		wantMenu bool
	}{
		{name: "Netease with stations", sourceID: "netease-music", wantMenu: true},
		{name: "other source", sourceID: "other"},
		{name: "without stations", sourceID: "netease-music", missing: []string{"stations"}},
		{name: "without station next", sourceID: "netease-music", missing: []string{"stationNext"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a, _, _ := playbackModeApp(test.sourceID, test.missing...)
			tt := ui.NewTester(a.view, 1200, 800)
			tt.Frame()
			_, hasMenu := tt.Find(T("Playback mode"))
			_, hasShuffle := tt.Find(T("Shuffle"))
			if hasMenu != test.wantMenu {
				t.Fatalf("playback mode menu present %v, want %v", hasMenu, test.wantMenu)
			}
			wantShuffle := !test.wantMenu
			if hasShuffle != wantShuffle {
				t.Fatalf("shuffle control present %v for menu support %v", hasShuffle, test.wantMenu)
			}
			if !test.wantMenu {
				if err := tt.Click(T("Shuffle")); err != nil {
					t.Fatal(err)
				}
				if !a.pl.Shuffle() {
					t.Fatal("shuffle control did not turn shuffle on")
				}
				if err := tt.Click(T("Repeat")); err != nil {
					t.Fatal(err)
				}
				if a.pl.Repeat() != player.RepeatAll {
					t.Fatalf("repeat control set %v, want repeat all", a.pl.Repeat())
				}
			}
		})
	}
}

// Only the source offering Heartbeat in playback controls loses its sidebar shortcut.
func TestPlaybackModeSidebar(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		missing      []string
		keepPage     bool
	}{
		{"Heartbeat mode", "netease-music", nil, false},
		{"unrelated source", "other", nil, true},
		{"no station playback", "netease-music", []string{"stationNext"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, lib, src := playbackModeApp(tc.source, tc.missing...)
			lib.stations, lib.stationsOnce = nil, false
			src.info.Navigation = []music.NavItem{
				{Title: "Heartbeat entry", Page: "heartbeat"},
				{Title: "Cloud tools", Page: "cloud-tools"},
			}
			tt := ui.NewTester(a.view, 1200, 800)
			tt.Frame()
			if _, visible := tt.Find("Heartbeat entry"); visible != tc.keepPage {
				t.Fatalf("Heartbeat sidebar entry visible %v, want %v", visible, tc.keepPage)
			}
			if err := tt.Click("Cloud tools"); err != nil {
				t.Fatal(err)
			}
			if want := (route{page: pageBrowse, src: lib.id, id: "cloud-tools"}); a.route.Peek() != want {
				t.Fatalf("cloud tools opened %+v, want %+v", a.route.Peek(), want)
			}
		})
	}
}

// Choosing a playback mode sets shuffle, repeat and Heartbeat state together.
func TestPlaybackModeMenuChangesPlayback(t *testing.T) {
	a, lib, src := playbackModeApp("netease-music")
	// A cold start relies on the plugin declaration, even though it is hidden.
	lib.stations, lib.stationsOnce = nil, false
	src.info.Navigation = []music.NavItem{{Title: "Heartbeat entry", Page: "heartbeat"}}
	requested := make(chan string, 2)
	posts := posts(a)
	track := song("heartbeat-song", "Recommended")
	track.Source = lib.id
	src.stationNext = func(id string) ([]music.Track, error) {
		requested <- id
		return []music.Track{track, {ID: "second", Source: lib.id}, {ID: "third", Source: lib.id}}, nil
	}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	a.pl.ToggleShuffle()
	a.pl.CycleRepeat()
	selectPlaybackMode(t, tt, "In order")
	if a.pl.Shuffle() || a.pl.Repeat() != player.RepeatOff || a.pl.ModeRadio() || a.pl.Radio() != "" {
		t.Fatalf("in order left shuffle %v, repeat %v, mode radio %v, radio %q", a.pl.Shuffle(), a.pl.Repeat(), a.pl.ModeRadio(), a.pl.Radio())
	}

	selectPlaybackMode(t, tt, "Repeat all")
	if a.pl.Shuffle() || a.pl.Repeat() != player.RepeatAll || a.pl.ModeRadio() || a.pl.Radio() != "" {
		t.Fatalf("repeat all left shuffle %v, repeat %v, mode radio %v, radio %q", a.pl.Shuffle(), a.pl.Repeat(), a.pl.ModeRadio(), a.pl.Radio())
	}

	selectPlaybackMode(t, tt, "Repeat one")
	if a.pl.Shuffle() || a.pl.Repeat() != player.RepeatOne || a.pl.ModeRadio() || a.pl.Radio() != "" {
		t.Fatalf("repeat one left shuffle %v, repeat %v, mode radio %v, radio %q", a.pl.Shuffle(), a.pl.Repeat(), a.pl.ModeRadio(), a.pl.Radio())
	}

	selectPlaybackMode(t, tt, "Shuffle")
	if !a.pl.Shuffle() || a.pl.Repeat() != player.RepeatOff || a.pl.ModeRadio() || a.pl.Radio() != "" {
		t.Fatalf("shuffle left shuffle %v, repeat %v, mode radio %v, radio %q", a.pl.Shuffle(), a.pl.Repeat(), a.pl.ModeRadio(), a.pl.Radio())
	}

	selectPlaybackMode(t, tt, "Heartbeat mode")
	if id := wait(t, requested, "Heartbeat station request"); id != "heartbeat" {
		t.Fatalf("requested station %q, want heartbeat", id)
	}
	until(t, posts, func() bool { return a.pl.Radio() != "" })
	if !a.pl.ModeRadio() || a.pl.Radio() == "" {
		t.Fatalf("Heartbeat mode state %v, radio %q", a.pl.ModeRadio(), a.pl.Radio())
	}
	if source, id, _ := radioParts(a.pl.Radio()); source != lib.id || id != "heartbeat" {
		t.Fatalf("radio source %q and id %q, want %q and heartbeat", source, id, lib.id)
	}

	selectPlaybackMode(t, tt, "In order")
	if a.pl.ModeRadio() || a.pl.Radio() != "" || a.pl.Shuffle() || a.pl.Repeat() != player.RepeatOff {
		t.Fatalf("leaving Heartbeat left mode radio %v, radio %q, shuffle %v, repeat %v", a.pl.ModeRadio(), a.pl.Radio(), a.pl.Shuffle(), a.pl.Repeat())
	}
}

// A song keeps its playback menu and position across a library switch, even
// before the listener has visited the stations page.
func TestPlaybackModeFollowsPlayingSong(t *testing.T) {
	a, lib, src := playbackModeApp("netease-music", "isLiked")
	lib.stations, lib.stationsOnce = nil, false
	src.info.Navigation = []music.NavItem{{Page: "heartbeat"}}
	ch := posts(a)
	tracks := []music.Track{{ID: "a", Source: lib.id}, {ID: "b", Source: lib.id}}
	src.stationNext = func(id string) ([]music.Track, error) {
		return []music.Track{tracks[0], {ID: "x", Source: lib.id}, {ID: "y", Source: lib.id}}, nil
	}
	a.pl.Cue(tracks)
	a.pl.Hold(32 * time.Second)
	current := a.pl.Current()
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Frame()
	a.switchSource("fake")
	tt.Frame()
	selectPlaybackMode(t, tt, "Heartbeat mode")
	until(t, ch, func() bool { return a.radioStarting.Peek() == "" })
	if q := a.pl.Queue(); !a.pl.ModeRadio() || len(q) != 3 || q[1].ID != "x" {
		t.Fatalf("expected recommendations after the current song, got %+v", q)
	}
	selectPlaybackMode(t, tt, "Repeat all")
	if q := a.pl.Queue(); len(q) != 2 || q[1].ID != "b" || a.pl.Repeat() != player.RepeatAll {
		t.Fatalf("expected original queue in repeat all, got %+v", q)
	}
	if a.pl.Current() != current || !a.pl.Playing() || a.pl.Position() != 32*time.Second {
		t.Fatal("switching playback mode interrupted the current song")
	}
	a.pl.Cue(sourced(song("c", "Other source")))
	tt.Frame()
	if err := tt.Click(T("Shuffle")); err != nil || !a.pl.Shuffle() {
		t.Fatalf("ordinary controls did not return with the new song: %v", err)
	}
}

// A stale first batch cannot replace another queue or a newer request for
// the same station after the listener switched out of Heartbeat and back.
func TestPlaybackModeIgnoresLateStart(t *testing.T) {
	a, lib, src := playbackModeApp("netease-music", "isLiked")
	ch := posts(a)
	src.stationNext = func(id string) ([]music.Track, error) {
		return []music.Track{{ID: "x", Source: lib.id}, {ID: "y", Source: lib.id}}, nil
	}
	a.pl.Cue([]music.Track{{ID: "a", Source: lib.id}})
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Frame()
	selectPlaybackMode(t, tt, "Heartbeat mode")
	first := wait(t, ch, "first response")
	selectPlaybackMode(t, tt, "Shuffle")
	selectPlaybackMode(t, tt, "Heartbeat mode")
	first()
	if a.pl.Radio() != "" || a.radioStarting.Peek() == "" || !a.pl.Shuffle() {
		t.Fatal("the first response replaced the pending second request")
	}
	a.pl.Cue([]music.Track{{ID: "b", Source: lib.id}})
	until(t, ch, func() bool { return a.radioStarting.Peek() == "" })
	if a.pl.ModeRadio() || a.pl.Current().ID != "b" || len(a.pl.Queue()) != 1 {
		t.Fatal("a late response changed the new queue")
	}
}

// A NetEase version without Heartbeat must not send the id to another station.
func TestPlaybackModeOlderPlugin(t *testing.T) {
	a, lib, _ := playbackModeApp("netease-music")
	lib.stations = []music.Station{{ID: "radio"}, {ID: "similar"}}
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Frame()
	if err := tt.Click(T("Shuffle")); err != nil || !a.pl.Shuffle() {
		t.Fatalf("ordinary shuffle didn't work on an older plugin: %v", err)
	}
}

// Picking a favorite in the plugin starts with that song, even on repeat one,
// and the shared mode menu can leave that station too.
func TestPlaybackModeSelectedFavorite(t *testing.T) {
	a, lib, src := playbackModeApp("netease-music", "isLiked")
	ch := posts(a)
	src.stationNext = func(id string) ([]music.Track, error) {
		return []music.Track{{ID: "42", Source: lib.id}, {ID: "x", Source: lib.id}, {ID: "y", Source: lib.id}}, nil
	}
	a.pl.Cue([]music.Track{{ID: "old", Source: lib.id}})
	a.pl.SetPlaybackMode(false, player.RepeatOne)
	a.playStation(lib, &music.Station{ID: "heartbeat:42", Name: "Favorite"})
	until(t, ch, func() bool { return a.radioStarting.Peek() == "" })
	if !a.pl.ModeRadio() || a.pl.Current().ID != "42" || a.pl.Repeat() != player.RepeatOff {
		t.Fatal("the chosen favorite didn't start a new station in order")
	}
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Frame()
	selectPlaybackMode(t, tt, "In order")
	if a.pl.Radio() != "" || a.pl.Current().ID != "42" {
		t.Fatal("leaving the seeded station interrupted the selected song")
	}
}

// Signing in is required before requesting recommendations, and an empty
// station leaves the original paused queue alone.
func TestPlaybackModeUnavailable(t *testing.T) {
	a, lib, src := playbackModeApp("netease-music", "isLiked")
	ch := posts(a)
	lib.account = nil
	src.stationNext = func(id string) ([]music.Track, error) { return nil, nil }
	a.pl.Cue([]music.Track{{ID: "a", Source: lib.id}, {ID: "b", Source: lib.id}})
	tt := ui.NewTester(a.view, 1000, 680)
	tt.Frame()
	selectPlaybackMode(t, tt, "Heartbeat mode")
	if !a.signIn.open.Peek() || a.signIn.lib != lib || a.radioStarting.Peek() != "" {
		t.Fatal("did not ask the station's listener to sign in")
	}
	a.signIn.open.Set(false)
	lib.account = &music.Account{ID: "listener"}
	tt.Frame()
	selectPlaybackMode(t, tt, "Heartbeat mode")
	until(t, ch, func() bool { return a.radioStarting.Peek() == "" })
	if a.toast.Peek() == "" || a.pl.Radio() != "" || len(a.pl.Queue()) != 2 || a.pl.Playing() {
		t.Fatal("an empty station didn't report the problem and leave the queue paused")
	}
}
