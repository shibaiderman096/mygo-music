package player

import (
	"slices"

	"mygo-music/internal/music"
)

// QueueSnapshot is a queue and playback mode saved before a mode radio.
type QueueSnapshot struct {
	Queue   []music.Track `json:"queue"`
	Order   []int         `json:"order"`
	At      int           `json:"at"`
	Shuffle bool          `json:"shuffle"`
	Repeat  RepeatMode    `json:"repeat"`
}

// PlayModeRadio starts at a specific recommendation chosen by the listener.
// The station supplies the order, even if the previous song was on repeat.
func (p *Player) PlayModeRadio(name string, tracks []music.Track, feed func(got func([]music.Track))) {
	if len(tracks) == 0 {
		return
	}
	p.shuffle, p.repeat = false, RepeatOff
	p.PlayQueue(tracks, 0)
	p.modeRadio = true
	p.radio, p.feed = name, feed
	p.refill()
	p.stateChanged()
}

// StartModeRadio continues the current track with the given recommendations,
// then asks feed for more. With no current track, it starts with the first
// recommendation. It returns false when there is nothing to play.
func (p *Player) StartModeRadio(name string, tracks []music.Track, feed func(got func([]music.Track))) bool {
	if p.track == nil || p.at < 0 || p.at >= len(p.order) {
		if len(tracks) == 0 {
			return false
		}
		p.PlayModeRadio(name, tracks, feed)
		return true
	}

	awaiting := p.awaiting
	snapshot := p.modeSnapshot
	if !p.modeRadio {
		snapshot = p.queueSnapshot()
	}
	p.endRadio()
	p.shuffle, p.repeat = false, RepeatOff
	p.modeRadio, p.modeSnapshot = true, snapshot
	p.radio, p.feed = name, feed

	kept := make([]music.Track, p.at+1)
	for i, index := range p.order[:p.at+1] {
		kept[i] = p.queue[index]
	}
	p.queue = kept
	p.order = make([]int, len(kept))
	for i := range p.order {
		p.order[i] = i
	}
	p.at = len(p.order) - 1
	p.appendTracks(tracks)
	if awaiting && p.at+1 < len(p.order) {
		p.load(p.at + 1)
		return true
	}
	if awaiting && p.feed == nil {
		p.awaiting, p.playing = false, false
		p.sync()
		return true
	}
	p.awaiting = awaiting
	p.queueChanged()
	return true
}

// ModeRadio reports whether the current radio is the mode-based radio.
func (p *Player) ModeRadio() bool { return p.modeRadio }

// SetPlaybackMode leaves the station, then applies both choices to the saved
// queue before advancing if playback was waiting for recommendations.
func (p *Player) SetPlaybackMode(shuffle bool, repeat RepeatMode) {
	awaiting := p.awaiting && p.modeSnapshot != nil
	if awaiting {
		p.awaiting = false
	}
	p.EndRadio()
	p.setShuffle(shuffle)
	p.repeat = repeat
	if awaiting {
		p.resumeAfterRadio()
		return
	}
	p.queueChanged()
}

func (p *Player) resumeAfterRadio() {
	switch {
	case p.repeat == RepeatOne:
		p.load(p.at)
	case p.at+1 < len(p.order):
		p.load(p.at + 1)
	case p.repeat == RepeatAll:
		p.load(0)
	default:
		p.playing = false
		p.sync()
	}
}

func (p *Player) setShuffle(shuffle bool) {
	if p.shuffle == shuffle {
		return
	}
	p.shuffle = shuffle
	if len(p.order) == 0 {
		return
	}
	cur := p.order[max(p.at, 0)]
	if p.shuffle {
		p.shuffleOrder(cur)
		p.at = 0
	} else {
		for i := range p.order {
			p.order[i] = i
		}
		p.at = cur
	}
}

func (p *Player) queueSnapshot() *QueueSnapshot {
	return &QueueSnapshot{
		Queue:   slices.Clone(p.queue),
		Order:   slices.Clone(p.order),
		At:      p.at,
		Shuffle: p.shuffle,
		Repeat:  p.repeat,
	}
}

func validOrder(order []int, at, size int) bool {
	if len(order) != size || at < 0 || at >= size {
		return false
	}
	seen := make([]bool, size)
	for _, index := range order {
		if index < 0 || index >= size || seen[index] {
			return false
		}
		seen[index] = true
	}
	return true
}

func (p *Player) restoreQueueSnapshot(s *QueueSnapshot, current *music.Track) {
	previous := p.at
	p.queue, p.order = slices.Clone(s.Queue), slices.Clone(s.Order)
	p.at = s.At
	p.shuffle, p.repeat = s.Shuffle, s.Repeat
	if current == nil {
		return
	}
	// Previous may have gone back into the shared history. Otherwise prefer
	// an upcoming copy to one the listener has already heard.
	for at := max(0, min(previous, s.At)); at < len(s.Order); at++ {
		track := s.Queue[s.Order[at]]
		if track.Source == current.Source && track.ID == current.ID {
			p.at = at
			return
		}
	}
	// A recommendation absent from the original list goes after the saved
	// song in both orders so turning off shuffle won't skip the rest.
	queueAt := s.Order[s.At] + 1
	p.queue = slices.Insert(p.queue, queueAt, *current)
	for i, index := range p.order {
		if index >= queueAt {
			p.order[i]++
		}
	}
	place := s.At + 1
	p.order = slices.Insert(p.order, place, queueAt)
	p.at = place
}
