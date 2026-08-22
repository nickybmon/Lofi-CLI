package model

import (
	tea "charm.land/bubbletea/v2"

	"github.com/bjarneo/cliamp/history"
	"github.com/bjarneo/cliamp/playlist"
)

// localStations returns the local provider's playlists, excluding the
// virtual "Recently Played" entry, so station cycling only ever lands on a
// real playlist file.
func (m *Model) localStations() []playlist.PlaylistInfo {
	if m.localProvider == nil {
		return nil
	}
	lists, err := m.localProvider.Playlists()
	if err != nil {
		return nil
	}
	stations := make([]playlist.PlaylistInfo, 0, len(lists))
	for _, pl := range lists {
		if pl.Name != history.PlaylistName {
			stations = append(stations, pl)
		}
	}
	return stations
}

// cycleStation loads the next (delta = 1) or previous (delta = -1) local
// station playlist, wrapping around at the ends of the list. It mirrors the
// playlist-load path used when a station is picked from the local provider's
// playlist browser, so playback, resume, and header state all update the
// same way.
func (m *Model) cycleStation(delta int) tea.Cmd {
	stations := m.localStations()
	if len(stations) == 0 {
		return nil
	}

	idx := -1
	for i, s := range stations {
		if s.ID == m.loadedPlaylist {
			idx = i
			break
		}
	}

	var next int
	switch {
	case idx < 0 && delta > 0:
		next = 0
	case idx < 0:
		next = len(stations) - 1
	default:
		next = (idx + delta + len(stations)) % len(stations)
	}
	target := stations[next]

	for i, pe := range m.providers {
		if pe.Key == "local" {
			m.provider = pe.Provider
			m.provPillIdx = i
			break
		}
	}
	m.activeProviderPlaylistID = target.ID
	m.provLoading = true
	m.status.Activityf(statusTTLShort, "Station: %s", target.Name)
	return m.fetchProviderTracks(target.ID)
}
