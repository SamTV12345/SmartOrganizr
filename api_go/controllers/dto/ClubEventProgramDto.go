package dto

// ClubEventProgramEntryDto is one piece in an event's ordered program (setlist).
// NoteID is optional so a free-text piece (or one whose library note was deleted)
// still survives; Title is always the display text.
type ClubEventProgramEntryDto struct {
	ID              string  `json:"id"`
	NoteID          *string `json:"noteId"`
	Title           string  `json:"title" validate:"required"`
	Position        int     `json:"position"`
	DurationMinutes *int    `json:"durationMinutes"`
	NoteText        *string `json:"noteText"`
	// ScoreID links the entry to a piece in the club's sheet music archive.
	ScoreID *string `json:"scoreId"`
}

// ClubEventProgramReplaceDto is the whole-program upsert payload. The server
// replaces the event's program with these entries in the given order.
type ClubEventProgramReplaceDto struct {
	Entries []ClubEventProgramEntryDto `json:"entries"`
}

// ClubEventPlaylistItemDto is one program entry resolved against the
// requesting player's own library, so the play mode can open their PDF.
type ClubEventPlaylistItemDto struct {
	EntryID      string  `json:"entryId"      validate:"required"`
	Title        string  `json:"title"        validate:"required"`
	Position     int     `json:"position"     validate:"required"`
	NoteText     *string `json:"noteText"`
	NoteID       *string `json:"noteId"`
	PdfAvailable bool    `json:"pdfAvailable" validate:"required"`
	Match        string  `json:"match"        validate:"required" enums:"part,choosePart,own,wikidata,title,none"`
	// Set when the entry links a club score: the member's part (if any) and
	// every part of the score to switch to.
	ScoreID  *string                    `json:"scoreId"`
	PartID   *string                    `json:"partId"`
	PartName *string                    `json:"partName"`
	Parts    []ClubEventPlaylistPartDto `json:"parts,omitempty"`
}

type ClubEventPlaylistPartDto struct {
	ID         string `json:"id"         validate:"required"`
	Name       string `json:"name"       validate:"required"`
	OwnSection bool   `json:"ownSection" validate:"required"`
}

// GemaWorkListDto is the work list of one event, for reporting the played
// pieces to GEMA by hand. It is not an official GEMA format.
type GemaWorkListDto struct {
	ClubName  string        `json:"clubName"  validate:"required"`
	EventName string        `json:"eventName" validate:"required"`
	Date      string        `json:"date"      validate:"required"` // RFC3339
	Location  string        `json:"location"  validate:"required"`
	Works     []GemaWorkDto `json:"works"     validate:"required"`
}

// GemaWorkDto is one played piece. Unknown values are null and listed in
// Missing; they are never guessed.
type GemaWorkDto struct {
	EntryID         string   `json:"entryId"  validate:"required"`
	Position        int      `json:"position" validate:"required"` // 1-based
	Title           string   `json:"title"    validate:"required"`
	Composer        *string  `json:"composer"`
	Arranger        *string  `json:"arranger"`
	DurationMinutes *int     `json:"durationMinutes"`
	Source          string   `json:"source"   validate:"required" enums:"score,note,none"`
	Missing         []string `json:"missing"  validate:"required" enums:"composer,arranger,duration"`
}
