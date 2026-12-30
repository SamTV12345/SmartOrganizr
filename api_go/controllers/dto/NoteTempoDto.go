package dto

// TempoDto is a metronome setting: beats per minute and beats per bar.
type TempoDto struct {
	Bpm         int `json:"bpm"         validate:"required"`
	BeatsPerBar int `json:"beatsPerBar" validate:"required"`
}

// NoteTempoDto is the caller's tempo for a PDF; Tempo is missing when none is saved.
type NoteTempoDto struct {
	Key   string    `json:"key"             validate:"required"`
	Tempo *TempoDto `json:"tempo,omitempty"`
}

type NoteTempoPutDto struct {
	Key         string `json:"key"         validate:"required"`
	Bpm         int    `json:"bpm"         validate:"required"`
	BeatsPerBar int    `json:"beatsPerBar" validate:"required"`
}
