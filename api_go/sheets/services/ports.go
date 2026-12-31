// Package services holds the use cases of sheet music. They load through the ports of the
// domain, let the domain decide, and store the outcome.
package services

import (
	"context"

	"api_go/kernel"
)

// Library is what sheet music needs to know about people's own pieces.
type Library interface {
	OwnsNote(ctx context.Context, user kernel.UserID, note kernel.NoteID) (bool, error)
}

// Archive is what sheet music needs to know about the parts of clubs. A problem with the
// rights of the user comes back as an error.
type Archive interface {
	MayReadPart(ctx context.Context, user kernel.UserID, part ClubPart) error
	MayChangePart(ctx context.Context, user kernel.UserID, part ClubPart) error
}

// ClubPart is the full address of a part.
type ClubPart struct {
	Club  kernel.ClubID
	Score kernel.ScoreID
	Part  kernel.PartID
}

// Logger is where background work reports problems nobody waits for.
type Logger interface {
	Errorf(template string, args ...any)
}
