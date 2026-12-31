// Package kernel holds what all contexts share: only the ids by which they refer to
// each other's things. No entities and no logic belong here.
package kernel

type (
	UserID  string
	ClubID  string
	NoteID  string // a piece in somebody's library
	ScoreID string // a piece in a club's archive
	PartID  string // a part of such a piece
)
