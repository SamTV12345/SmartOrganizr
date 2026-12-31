package dto

// ConductDto tells who leads through the program of an event and which piece is open.
type ConductDto struct {
	Active bool `json:"active" validate:"required"`
	// Mine: the caller conducts, on this device or another one.
	Mine bool `json:"mine" validate:"required"`
	// MayConduct: the caller may start conducting.
	MayConduct bool   `json:"mayConduct" validate:"required"`
	Name       string `json:"name,omitempty"`
	EntryID    string `json:"entryId,omitempty"`
}

// ConductLeadDto opens a piece of the program for everybody.
type ConductLeadDto struct {
	EntryID string `json:"entryId" validate:"required"`
}
