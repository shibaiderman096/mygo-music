package app

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

// Older NetEase plugins also export stationNext, but don't know heartbeat.
// Before the stations page has loaded, the plugin advertises it in navigation.
func (lib *library) offersHeartbeat() bool {
	if lib == nil || lib.id != "netease-music" || !lib.can("stations") || !lib.can("stationNext") {
		return false
	}
	lib.pageRev.Get()
	if lib.stationsOnce {
		for _, st := range lib.stations {
			if st.ID == "heartbeat" {
				return true
			}
		}
		return false
	}
	for _, nav := range lib.src.Info().Navigation {
		if nav.Page == "heartbeat" {
			return true
		}
	}
	return false
}

func isHeartbeat(name string) bool {
	src, id, _ := radioParts(name)
	return src == "netease-music" && (id == "heartbeat" || strings.HasPrefix(id, "heartbeat:"))
}

// Follow the song, even while browsing another library. With an empty queue
// the active source can start Heartbeat with the first recommendation.
func (a *app) heartbeatLibrary() *library {
	a.libsRev.Get()
	lib := a.libSig.Get()
	if radio := a.ps.radio.Get(); isHeartbeat(radio) {
		src, _, _ := radioParts(radio)
		return a.libOf(src)
	}
	if tr := a.ps.track.Get(); tr != nil {
		if tr.ShowID != "" {
			return nil
		}
		if tr.Source != "" {
			lib = a.libOf(tr.Source)
		}
	}
	if lib.offersHeartbeat() {
		return lib
	}
	return nil
}

// The icon and the check mark in the menu describe the same playback mode.
func (a *app) playbackModeButton(lib *library, dim style.Color, on func() style.Color, size float32) {
	icon := func() *ui.SVG {
		switch {
		case isHeartbeat(a.radioStarting.Get()), isHeartbeat(a.ps.radio.Get()):
			return iconHeartbeat
		case a.ps.radio.Get() != "":
			return iconRadio
		case a.ps.repeat.Get() == player.RepeatOne:
			return iconRepeat1
		case a.ps.shuffle.Get():
			return iconShuffle
		case a.ps.repeat.Get() == player.RepeatAll:
			return iconRepeat
		default:
			return iconInOrder
		}
	}
	b := iconButtonDyn(icon, size, func() style.Color {
		switch icon() {
		case iconHeartbeat:
			return a.pal.accent
		case iconInOrder:
			return dim
		}
		return on()
	}, func() string { return T("Playback mode") }).Key("playback-mode")
	b.Tooltip(func() string {
		if isHeartbeat(a.radioStarting.Get()) {
			return T("Tuning in…")
		}
		if isHeartbeat(a.ps.radio.Get()) {
			return T("Heartbeat mode")
		}
		return T("Playback mode")
	})
	b.Menu(func(m *ui.Menu) {
		current := icon()
		choice := func(label string, symbol *ui.SVG, shuffle bool, repeat player.RepeatMode) {
			m.Item(label).Checked(current == symbol).OnClick(func() {
				a.radioStarting.Set("")
				a.pl.SetPlaybackMode(shuffle, repeat)
			})
		}
		choice(T("In order"), iconInOrder, false, player.RepeatOff)
		choice(T("Repeat all"), iconRepeat, false, player.RepeatAll)
		choice(T("Repeat one"), iconRepeat1, false, player.RepeatOne)
		choice(T("Shuffle"), iconShuffle, true, player.RepeatOff)
		m.Separator()
		m.Item(T("Heartbeat mode")).Checked(current == iconHeartbeat).OnClick(func() {
			if a.heartbeatLibrary() != lib || isHeartbeat(a.pl.Radio()) || isHeartbeat(a.radioStarting.Peek()) {
				return
			}
			a.playStation(lib, &music.Station{ID: "heartbeat", Name: T("Heartbeat mode")})
		})
	})
}
