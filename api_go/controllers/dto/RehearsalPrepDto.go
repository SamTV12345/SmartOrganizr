package dto

// RehearsalHintDto is one practice hint of a club event, as one member sees it.
type RehearsalHintDto struct {
	ID          string  `json:"id"          validate:"required"`
	ScoreID     *string `json:"scoreId"`
	Title       string  `json:"title"       validate:"required"`
	SectionID   *string `json:"sectionId"`
	SectionName *string `json:"sectionName"`
	BarFrom     *int    `json:"barFrom"`
	BarTo       *int    `json:"barTo"`
	Text        string  `json:"text"        validate:"required"`
	Position    int     `json:"position"    validate:"required"`
	// ForMe is true for hints without a section and for the caller's own section.
	ForMe bool `json:"forMe" validate:"required"`
	// Practiced is the caller's own, private tick.
	Practiced bool `json:"practiced" validate:"required"`
	// PlayStart is the 1-based place of the piece in the event's playlist; set
	// when the play mode has something to show for the caller.
	PlayStart *int `json:"playStart"`
	// PartID is the caller's part in the archive; only set without PlayStart.
	PartID *string `json:"partId"`
}

// RehearsalHintUpsertDto creates or edits a hint. An empty title falls back to
// the title of the linked score.
type RehearsalHintUpsertDto struct {
	ScoreID   *string `json:"scoreId"`
	Title     string  `json:"title"`
	SectionID *string `json:"sectionId"`
	BarFrom   *int    `json:"barFrom"`
	BarTo     *int    `json:"barTo"`
	Text      string  `json:"text"`
}

// RehearsalHintOrderDto lists every hint id of the event in the new order.
type RehearsalHintOrderDto struct {
	IDs []string `json:"ids" validate:"required"`
}

type RehearsalHintPracticedDto struct {
	Practiced bool `json:"practiced" validate:"required"`
}
