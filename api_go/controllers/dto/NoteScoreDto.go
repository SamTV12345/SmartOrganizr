package dto

import "time"

// NoteScoreDto is the recognized sheet music of a piece.
type NoteScoreDto struct {
	// Available tells whether this server can recognize sheet music at all.
	Available bool `json:"available"`
	// Status is empty (never tried), RUNNING, DONE or FAILED.
	Status string `json:"status"`
	// Error is NO_STAVES, TIMEOUT or FAILED when Status is FAILED.
	Error string `json:"error,omitempty"`
	// MusicXML is the last good result, also while Status is RUNNING or FAILED.
	MusicXML  string     `json:"musicXml,omitempty"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// NoteScorePutDto carries notes that were corrected by hand.
type NoteScorePutDto struct {
	MusicXML string `json:"musicXml"`
}
