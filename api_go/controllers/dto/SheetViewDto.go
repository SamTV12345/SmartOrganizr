package dto

// ViewDto is how a player wants to see the read notes of a sheet.
type ViewDto struct {
	From      string `json:"from"      validate:"required" enums:"concert,bb,eb,f"` // the notes are written for
	To        string `json:"to"        validate:"required" enums:"concert,bb,eb,f"` // the player's instrument
	Octave    int    `json:"octave"    validate:"required"`
	ReadNotes bool   `json:"readNotes" validate:"required"` // instead of the PDF
}

// SheetViewDto is the caller's view of a sheet; View is missing when none is saved.
type SheetViewDto struct {
	Key  string   `json:"key"            validate:"required"`
	View *ViewDto `json:"view,omitempty"`
}

type SheetViewPutDto struct {
	Key       string `json:"key"       validate:"required"`
	From      string `json:"from"      validate:"required" enums:"concert,bb,eb,f"`
	To        string `json:"to"        validate:"required" enums:"concert,bb,eb,f"`
	Octave    int    `json:"octave"    validate:"required"`
	ReadNotes bool   `json:"readNotes" validate:"required"`
}
