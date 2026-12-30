package dto

// LineupSectionDto is the lineup of one section (Register) for one event.
// Status is OK, UNSURE or MISSING; it is absent when the section has no minimum.
type LineupSectionDto struct {
	SectionID   string `json:"sectionId" validate:"required"`
	SectionName string `json:"sectionName" validate:"required"`
	MinLineup   *int   `json:"minLineup,omitempty"`
	YesCount    int    `json:"yesCount" validate:"required"`
	MaybeCount  int    `json:"maybeCount" validate:"required"`
	OpenCount   int    `json:"openCount" validate:"required"`
	// NoCount covers declined members and those with an absence.
	NoCount int    `json:"noCount" validate:"required"`
	Status  string `json:"status,omitempty" enums:"OK,UNSURE,MISSING"`
	// Members is only filled for a single event, limited to the rows the
	// club's feedback visibility lets the caller see.
	Members []LineupMemberDto `json:"members,omitempty"`
}

// LineupMemberDto is one member of a section in the lineup of an event.
type LineupMemberDto struct {
	UserID      string `json:"userId" validate:"required"`
	DisplayName string `json:"displayName" validate:"required"`
	Answer      string `json:"answer" validate:"required" enums:"YES,MAYBE,OPEN,NO,ABSENT"`
}

// EventLineupDto is the lineup check of one event.
type EventLineupDto struct {
	EventID  string             `json:"eventId" validate:"required"`
	Sections []LineupSectionDto `json:"sections" validate:"required"`
	// UnassignedCount is the number of members without a section; they are not
	// part of any check. Always 0 for section events.
	UnassignedCount int `json:"unassignedCount" validate:"required"`
	// NamesHidden is true when the feedback visibility hides at least one member.
	NamesHidden bool `json:"namesHidden"`
}
